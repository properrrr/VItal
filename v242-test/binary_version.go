package main

import (
	"bytes"
	"debug/pe"
 "io"
 "iter"
	"os"
	"path"
	"regexp"
	"strings"
)

const bannerEvidence = "Embedded mod version banner"
const maxBannerBytes = 64 << 20
const bannerChunk = 1 << 20
// Covers two 256-character UTF-16 strings plus alignment, or a Rust record.
const bannerOverlap = 2048
type bannerBlock struct { data []byte; continuation bool }
func streamBanner(r io.Reader, size int, yield func(bannerBlock)bool) bool {
 if size<=0 || size>maxBannerBytes{return false}
 buf:=make([]byte,min(size,bannerChunk)+bannerOverlap)
 carry:=0
 for size>0{
  n:=min(size,bannerChunk)
  if _,err:=io.ReadFull(r,buf[carry:carry+n]);err!=nil{return false}
  if !yield(bannerBlock{buf[:carry+n],carry!=0}){return false}
  size-=n
  if size>0{copy(buf,buf[carry+n-bannerOverlap:carry+n]);carry=bannerOverlap}
 }
 return true
}

// These patterns accept version strings, not arbitrary numbers. The generic
// search requires the installed mod's identity directly next to the version.
const bannerVersionPattern = `[vV]?[0-9]+(?:\.[0-9]+){1,3}(?:-[A-Za-z]+(?:[.-]?[0-9]+)?)?(?:\+[A-Za-z0-9.-]+)?`

var vibrantBanner = regexp.MustCompile(`(?i)^VIbrant\s+(` + bannerVersionPattern + `)(?:-vise)?\s+-\s+Emergency Lighting Enhancement by Proper(?:\s+-\s+.*)?$`)

type textRun struct {
	text       string
	start, end int
	wide       bool
}

func bannerRuns(data []byte, accept func(textRun)) {
	// Scan printable NUL-terminated ASCII strings. Never load/execute the DLL.
	for i := 0; i < len(data); {
		if data[i] < 32 || data[i] > 126 {
			i++
			continue
		}
		start := i
		for i < len(data) && data[i] >= 32 && data[i] <= 126 {
			i++
		}
		if i < len(data) && data[i] == 0 && i-start >= 3 && i-start <= 256 {
			accept(textRun{string(data[start:i]), start, i, false})
		}
	}
	// Also recognize UTF-16LE ASCII-subset banners at either alignment.
	for offset := 0; offset < 2; offset++ {
		for i := offset; i+1 < len(data); {
			if data[i] < 32 || data[i] > 126 || data[i+1] != 0 {
				i += 2
				continue
			}
			start := i
			for i+1 < len(data) && data[i] >= 32 && data[i] <= 126 && data[i+1] == 0 {
				i += 2
			}
			count := (i - start) / 2
			if i+1 < len(data) && data[i] == 0 && data[i+1] == 0 && count >= 3 && count <= 256 {
				s := make([]byte, 0, count)
				for j := start; j < i; j += 2 {
					s = append(s, data[j])
				}
				accept(textRun{string(s), start, i, true})
			}
		}
	}
}

func printableASCII(b []byte) bool {
	for _, c := range b {
		if c < 32 || c > 126 {
			return false
		}
	}
	return true
}

func bannerIdentities(rel, repo string) map[string]bool {
	names := map[string]bool{}
	for _, raw := range []string{searchName(rel), path.Base(repo)} {
		n := normalized(raw)
		if len(n) >= 4 && len(n) <= 60 {
			names[n] = true
		}
	}
	return names
}
func identityPattern(n string) string {
	// Permit punctuation differences: vi_stance, VI-Stance, VI Stance.
	chars := strings.Split(n, "")
	return strings.Join(chars, `[-_. ]*`)
}
func bannerFromSections(sections [][]byte, rel, repo string) string {
	return detectBanner(func(yield func(bannerBlock)bool){for _,b:=range sections{if !yield(bannerBlock{b,false}){return}}},rel,repo)
}
func detectBanner(blocks iter.Seq[bannerBlock],rel,repo string)string{
 ids := bannerIdentities(rel, repo)
	if len(ids) == 0 {
		return ""
	}
	var parts []string
	for n := range ids {
		parts = append(parts, identityPattern(n))
	}
	generic := regexp.MustCompile(`(?i)^\s*\[?(?:` + strings.Join(parts, "|") + `)\]?[\s:=-]+(?:(?:version|ver)\s*[:=]?\s*)?(` + bannerVersionPattern + `)(?:$|[\s,;()\]])`)
	candidates := map[parsedVersion]string{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if parsed, ok := parseVersion(v); ok {
			if _, exists := candidates[parsed]; !exists {
				candidates[parsed] = strings.ToLower(v)
			}
		}
	}
	// Rust's compact formatting records can contain length-prefixed literal
	// fragments separated by an argument marker, without NUL terminators.
	// Only accept the exact mod identity at the start of a literal, a bounded
	// version and an adjacent startup phrase. This excludes arbitrary
	// dependency versions, documentation and update/changelog strings.
	startup := regexp.MustCompile(`(?i)^(?:[[:space:][:punct:]]*)(?:loaded(?: into process)?|initiali[sz]ed|starting|started|ready)(?:[[:space:][:punct:]]|$)`)
	fullLiteral := regexp.MustCompile(`(?i)^\s*(?:` + strings.Join(parts, "|") + `)[\s:=-]+(?:(?:version|ver)\s*[:=]?\s*)?(` + bannerVersionPattern + `)[ \t]*(?:[(:\[])?[ \t]*$`)
	for block:=range blocks {
 data:=block.data
		for i := 0; i+3 < len(data); i++ {
			n := int(data[i])
			if n < 8 || n > 127 || i+1+n+2 > len(data) {
				continue
			}
			if data[i+1+n] != 0xc0 {
				continue
			}
			fragment := data[i+1 : i+1+n]
			// The argument marker must be followed by a second length-
			// prefixed, printable literal containing startup context.
			j := i + 1 + n + 1
			k := int(data[j])
			if k < 5 || k > 127 || j+1+k > len(data) {
				continue
			}
			next := data[j+1 : j+1+k]
			if !printableASCII(fragment) || !printableASCII(next) || !startup.Match(next) {
				continue
			}
			if m := fullLiteral.FindSubmatch(fragment); len(m) > 0 {
				add(string(m[1]))
			}
		}
		prior := map[bool]textRun{}
		bannerRuns(data, func(run textRun) {
			// Ignore a potentially truncated first string in an overlapping window.
 if block.continuation && run.start<2{return}
 s := strings.TrimSpace(run.text)
			if ids["vibrant"] {
				if m := vibrantBanner.FindStringSubmatch(s); len(m) > 0 {
					// "-vise" identifies the integration target, not the mod release.
					add(strings.TrimSuffix(strings.ToLower(m[1]), "-vise"))
					prior[run.wide] = run
					return
				}
			}
			if m := generic.FindStringSubmatch(s); len(m) > 0 {
				add(m[1])
			}
			// Some builds store their name and version as adjacent NUL-terminated
			// constants, e.g. vi-stance\0 0.8.8-proper.4\0. Require the exact identity
			// and immediately adjacent, all-zero padding to avoid unrelated libraries.
			if p, ok := prior[run.wide]; ok && ids[normalized(strings.TrimSpace(p.text))] && run.start >= p.end && run.start-p.end <= 8 {
				if bytes.Count(data[p.end:run.start], []byte{0}) == run.start-p.end {
					add(s)
				}
			}
			prior[run.wide] = run
		})
	}
	// Conflicting embedded versions are deliberately not guessed.
	if len(candidates) != 1 {
		return ""
	}
	for _, v := range candidates {
		return v
	}
	return ""
}

func binaryBannerVersion(file, rel, repo string) string {
	st, e := os.Lstat(file)
	if e != nil || !st.Mode().IsRegular() || isReparse(st) || st.Size() <= 0 || st.Size() > 64<<20 {
		return ""
	}
	f, e := pe.Open(file)
	if e != nil {
		return ""
	}
	defer f.Close()
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 && f.Machine != pe.IMAGE_FILE_MACHINE_I386 {
		return ""
	}
	complete:=true
 result:=detectBanner(func(yield func(bannerBlock)bool){
	remaining := maxBannerBytes
	for _, s := range f.Sections {
		name := strings.ToLower(s.Name)
		if !(strings.HasPrefix(name, ".rdata") || name == ".data" || name == ".rodata") {
			continue
		}
		// Ignore executable sections and refuse oversized/unbounded reads.
		if s.Characteristics&0x20000000 != 0 || s.Size == 0 {
			continue
		}
		if int64(s.Size)>int64(remaining)|| !streamBanner(s.Open(),int(s.Size),yield){
 complete=false;return
 }
 remaining-=int(s.Size)
 }
 },rel,repo)
 if !complete{
			return ""
		}
		return result
}

func customBannerStatus(r *Row, trusted bool) bool {
	if !strings.HasPrefix(r.Evidence, bannerEvidence) {
		return false
	}
	local, lok := parseVersion(r.Installed)
	remote, rok := parseVersion(r.Latest)
	if !lok || !rok || local.qualifier == remote.qualifier {
		return false
	}
	switch local.qualifier {
	case "", "alpha", "beta", "rc":
		return false
	}
	if !trusted {
		r.Status = "Custom build / review repo"
		return true
	}
	for i := range local.n {
		if local.n[i] > remote.n[i] {
			if local.qualifier == "rp" {
				r.Status = "Test build ahead of release"
			} else {
				r.Status = "Custom build ahead of release"
			}
			return true
		}
		if local.n[i] < remote.n[i] {
			break
		}
	}
	r.Status = "Custom build / compare release"
	return true
}
