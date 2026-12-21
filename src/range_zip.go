package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

const rangeBlockSize int64 = 256 << 10
const maxRangePerArchive int64 = 5 << 20
const maxRangeZIP int64 = 4 << 30

// HTTP ReaderAt only consumes exact, bounded 206 responses. It never reads a
// 200/full-file response, so a server that doesn't support Range is harmless.
type rangeZipReader struct {
	size, remaining int64
	shared          *int64
	blocks          map[int64][]byte
	fetch           func(int64, int64) ([]byte, error)
}

func (rr *rangeZipReader) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fail("Invalid ZIP offset")
	}
	done := 0
	for len(p) > 0 && off < rr.size {
		base := off / rangeBlockSize * rangeBlockSize
		b, ok := rr.blocks[base]
		if !ok {
			count := rangeBlockSize
			if rr.size-base < count {
				count = rr.size - base
			}
			if count > rr.remaining || rr.shared == nil || count > *rr.shared {
				return done, fail("ZIP range budget exhausted")
			}
			rr.remaining -= count
			*rr.shared -= count
			v, e := rr.fetch(base, count)
			if e != nil {
				return done, e
			}
			if int64(len(v)) != count {
				return done, fail("Incomplete ZIP range")
			}
			b = v
			rr.blocks[base] = b
		}
		n := copy(p, b[off-base:])
		if n == 0 {
			return done, io.ErrUnexpectedEOF
		}
		done += n
		off += int64(n)
		p = p[n:]
	}
	if len(p) > 0 {
		return done, io.EOF
	}
	return done, nil
}

func newHTTPRangeReader(ctx context.Context, asset Asset, shared *int64) *rangeZipReader {
	if asset.Size <= 0 || asset.Size > maxRangeZIP {
		return nil
	}
	u, e := url.Parse(asset.URL)
	if e != nil || !permitted(u) {
		return nil
	}
	raw := asset.URL
	return &rangeZipReader{size: asset.Size, remaining: maxRangePerArchive, shared: shared, blocks: map[int64][]byte{}, fetch: func(off, count int64) ([]byte, error) {
		u, e := url.Parse(raw)
		if e != nil || !permitted(u) {
			return nil, fail("Untrusted ZIP range URL")
		}
		req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
		if e != nil {
			return nil, e
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+count-1))
		req.Header.Set("Accept-Encoding", "identity")
		req.Header.Set("User-Agent", "VItal/"+version)
		res, e := client.Do(req)
		if e != nil {
			return nil, e
		}
		defer res.Body.Close()
		expected := fmt.Sprintf("bytes %d-%d/%d", off, off+count-1, asset.Size)
		if res.StatusCode != http.StatusPartialContent || res.Header.Get("Content-Range") != expected ||
			(res.ContentLength >= 0 && res.ContentLength != count) ||
			(res.Header.Get("Content-Encoding") != "" && res.Header.Get("Content-Encoding") != "identity") {
			return nil, fail("Server did not provide the exact requested ZIP range")
		}
		// Reuse the exact permitted CDN URL returned by GitHub instead of
		// repeating its redirect for each block. Never expose signed URLs.
		if res.Request != nil && permitted(res.Request.URL) {
			raw = res.Request.URL.String()
		}
		b, e := io.ReadAll(io.LimitReader(res.Body, count+1))
		if e != nil {
			return nil, e
		}
		if int64(len(b)) != count {
			return nil, fail("Incomplete ZIP range response")
		}
		return b, nil
	}}
}
func (b *checkBudget) remoteZip(ctx context.Context, a Asset) (*zip.Reader, error) {
	if b.ranges == nil {
		b.ranges = map[string]*zip.Reader{}
	}
	key := a.URL + "|" + strconv.FormatInt(a.Size, 10)
	if z, ok := b.ranges[key]; ok {
		if z == nil {
			return nil, fail("ZIP range unavailable")
		}
		return z, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	rr := newHTTPRangeReader(ctx, a, &b.bytes)
	if rr == nil {
		return nil, fail("ZIP range not eligible")
	}
	z, e := zip.NewReader(rr, a.Size)
	if e != nil || len(z.File) > 5000 {
		b.ranges[key] = nil
		return nil, fail("ZIP range index unavailable or too large")
	}
	b.ranges[key] = z
	return z, nil
}
func zipNamedFile(z *zip.Reader, name string) *zip.File {
	var match *zip.File
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() || !relOK(f.Name) || !strings.EqualFold(path.Base(f.Name), name) {
			continue
		}
		if match != nil {
			return nil
		}
		match = f
	}
	return match
}
func binaryFromRange(z *zip.Reader, aliases []string, localHash string) (bool, bool) {
	// Return match, conclusive. A large ZIP may contain more than the DLL;
	// this identifies the binary only, never the whole package.
	var selected *zip.File
	for _, name := range aliases {
		if f := zipNamedFile(z, name); f != nil {
			if selected != nil && selected != f {
				return false, false
			}
			selected = f
		}
	}
	if selected == nil {
		return false, false
	}
	if selected.UncompressedSize64 > 32<<20 || selected.CompressedSize64 > uint64(maxRangePerArchive) {
		return false, false
	}
	f, e := selected.Open()
	if e != nil {
		return false, false
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, (32<<20)+1))
	if e != nil || n > 32<<20 || uint64(n) != selected.UncompressedSize64 {
		return false, false
	}
	return fmt.Sprintf("%x", h.Sum(nil)) == localHash, true
}

type rangeMatch struct {
	tag                    string
	matched, latestChecked bool
}

func (b *checkBudget) matchLarge(ctx context.Context, r Row, rs []Release) rangeMatch {
	if r.LocalHash == "" {
		return rangeMatch{}
	}
	aliases := aliasesFor(r.Rel)
	found := map[string]bool{}
	attempts := 0
	latestChecked := false
	// Always attempt the selected latest release first.
	ordered := append([]Release(nil), rs...)
	for i := range ordered {
		if ordered[i].Tag == r.Latest {
			ordered[0], ordered[i] = ordered[i], ordered[0]
			break
		}
	}
	for _, rel := range ordered {
		if rel.Draft || attempts >= 4 || ctx.Err() != nil {
			continue
		}
		for _, a := range rel.Assets {
			if attempts >= 4 || a.Size <= 8<<20 || !assetCandidate(a, aliases) || !strings.HasSuffix(strings.ToLower(a.Name), ".zip") {
				continue
			}
			attempts++
			z, e := b.remoteZip(ctx, a)
			if e != nil {
				continue
			}
			hit, conclusive := binaryFromRange(z, aliases, r.LocalHash)
			if rel.Tag == r.Latest && conclusive {
				latestChecked = true
			}
			if hit {
				found[rel.Tag] = true
			}
		}
	}
	if len(found) > 1 {
		return rangeMatch{"", true, latestChecked}
	}
	for tag := range found {
		return rangeMatch{tag, true, latestChecked}
	}
	return rangeMatch{"", false, latestChecked}
}
