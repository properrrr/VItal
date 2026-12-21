package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"image"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const maxLogoBytes = 6 << 20

//go:embed vanity-logo.png
var bundledVanityArt []byte

type artTreeItem struct {
	Path, Type string
	Size       int64
}
type artCandidate struct {
	Path  string
	Score int
}

var knownArt = map[string]struct{ Branch, Path string }{
	// Canonical artwork explicitly used by the project's README, and larger
	// than the old 2 MiB limit. Do not replace this with the developer avatar.
	"properrrr/vanity": {"main", "VanIty-Logo.png"},
}

func artPixels(b []byte) []byte {
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 8<<20 {
		return nil
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return nil
	}
	return squareArtwork(im)
}
func artImagePath(p string) bool {
	if !relOK(p) {
		return false
	}
	switch strings.ToLower(path.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}
func excludedArtwork(s string) bool {
	s = normalized(s)
	for _, word := range []string{"avatar", "profilepic", "sponsor", "screenshot", "badge", "donate", "patreon", "discord", "dependency", "readmebadge"} {
		if strings.Contains(s, word) {
			return true
		}
	}
	return false
}
func artworkScore(repo, p string) int {
	if !artImagePath(p) || excludedArtwork(p) {
		return 0
	}
	slug := normalized(path.Base(repo))
	n := normalized(strings.TrimSuffix(path.Base(p), path.Ext(p)))
	if len(slug) >= 4 && strings.Contains(n, slug) {
		if strings.Contains(n, "logo") || strings.Contains(n, "icon") {
			return 120
		}
		if n == slug {
			return 110
		}
		if strings.Contains(n, "banner") {
			return 95
		}
	}
	switch n {
	case "logo", "modlogo", "projectlogo":
		return 70
	case "icon", "modicon", "appicon", "projecticon":
		return 65
	case "banner", "projectbanner", "modbanner":
		return 40
	}
	return 0
}
func rankArt(repo string, tree []artTreeItem) []artCandidate {
	var result []artCandidate
	for _, f := range tree {
		if f.Type != "blob" || f.Size <= 0 || f.Size > maxLogoBytes {
			continue
		}
		score := artworkScore(repo, f.Path)
		if score > 0 {
			result = append(result, artCandidate{f.Path, score})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return len(result[i].Path) < len(result[j].Path)
		}
		return result[i].Score > result[j].Score
	})
	return result
}

var markdownImage = regexp.MustCompile(`!\[([^\]]*)\]\(\s*<?([^\s)>]+)>?(?:\s+["'][^)]*["'])?\s*\)`)
var htmlImage = regexp.MustCompile(`(?is)<img\b[^>]*>`)
var imgSrc = regexp.MustCompile(`(?i)\bsrc\s*=\s*["']([^"']+)["']`)
var imgAlt = regexp.MustCompile(`(?i)\balt\s*=\s*["']([^"']+)["']`)

func readmeArt(repo, branch string, b []byte) []artCandidate {
	// Only repo-relative paths or matching raw.githubusercontent.com images.
	// Never fetch third-party badge URLs, sponsor images or other repos.
	var out []artCandidate
	seen := map[string]bool{}
	add := func(raw, alt string) {
		raw = strings.TrimSpace(raw)
		u, e := url.Parse(raw)
		if e != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return
		}
		p := u.Path
		if u.IsAbs() {
			base := "/" + repo + "/" + branch + "/"
			if u.Scheme != "https" || u.Host != "raw.githubusercontent.com" || !strings.HasPrefix(p, base) {
				return
			}
			p = strings.TrimPrefix(p, base)
		} else if u.Host != "" || strings.HasPrefix(p, "/") {
			return
		}
		p = strings.TrimPrefix(p, "./")
		if !artImagePath(p) || excludedArtwork(p+" "+alt) {
			return
		}
		score := artworkScore(repo, p)
		slug := normalized(path.Base(repo))
		an := normalized(alt)
		// A clearly named README logo can also identify a non-standard filename.
		if len(slug) >= 4 && strings.Contains(an, slug) && (strings.Contains(an, "logo") || strings.Contains(an, "icon") || strings.Contains(an, "banner")) {
			if score < 80 {
				score = 80
			}
		}
		if score <= 0 || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, artCandidate{p, score + 35})
	}
	for _, m := range markdownImage.FindAllSubmatch(b, 30) {
		add(string(m[2]), string(m[1]))
	}
	for _, tag := range htmlImage.FindAll(b, 30) {
		src := imgSrc.FindSubmatch(tag)
		if len(src) == 0 {
			continue
		}
		alt := ""
		if m := imgAlt.FindSubmatch(tag); len(m) > 0 {
			alt = string(m[1])
		}
		add(string(src[1]), alt)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}
func rawRepoImage(repo, branch, p string) string {
	if !validRepo(repo) || branch == "" || !artImagePath(p) {
		return ""
	}
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return "https://raw.githubusercontent.com/" + repo + "/" + url.PathEscape(branch) + "/" + strings.Join(parts, "/")
}
func repositoryArt(ctx context.Context, repo string) []byte {
	if !validRepo(repo) {
		return nil
	}
	cache := filepath.Join(data, "art-v2.2.2", strings.NewReplacer("/", "--", ":", "--").Replace(strings.ToLower(repo))+".rgba")
	if st, e := os.Stat(cache); e == nil && time.Since(st.ModTime()) < 7*24*time.Hour {
		if b, e := os.ReadFile(cache); e == nil && len(b) == modArtSize*modArtSize*4 {
			return b
		}
	}
	pull := func(raw string) []byte {
		if raw == "" || ctx.Err() != nil {
			return nil
		}
		b, e := fetchContext(ctx, raw, maxLogoBytes)
		if e != nil {
			return nil
		}
		pixels := artPixels(b)
		if pixels != nil {
			_ = write(cache, pixels)
		}
		return pixels
	}
	if known, ok := knownArt[strings.ToLower(repo)]; ok {
		if p := pull(rawRepoImage(repo, known.Branch, known.Path)); p != nil {
			return p
		}
		if strings.EqualFold(repo, "properrrr/VanIty") {
			return artPixels(bundledVanityArt)
		}
	}
	var info RepoInfo
	b, e := fetchContext(ctx, apiRepo(repo), 1<<20)
	if e != nil || json.Unmarshal(b, &info) != nil {
		return nil
	}

	if info.DefaultBranch == "" {
		return nil
	}
	// Try declared project artwork, then ranked logo/icon files.
	var candidates []artCandidate
	b, e = fetchContext(ctx, "https://raw.githubusercontent.com/"+repo+"/"+url.PathEscape(info.DefaultBranch)+"/README.md", 512<<10)
	if e == nil {
		candidates = readmeArt(repo, info.DefaultBranch, b)
	}
	seen := map[string]bool{}
	attempts := 0
	try := func(c []artCandidate) []byte {
		for _, v := range c {
			if ctx.Err() != nil || attempts >= 3 {
				break
			}
			if seen[v.Path] {
				continue
			}
			seen[v.Path] = true
			attempts++
			if p := pull(rawRepoImage(repo, info.DefaultBranch, v.Path)); p != nil {
				return p
			}
		}
		return nil
	}
	if p := try(candidates); p != nil {
		return p
	}
	var tree struct{ Tree []artTreeItem }
	b, e = fetchContext(ctx, "https://api.github.com/repos/"+repo+"/git/trees/"+url.PathEscape(info.DefaultBranch)+"?recursive=1", 4<<20)
	if e == nil && json.Unmarshal(b, &tree) == nil {
		if p := try(rankArt(repo, tree.Tree)); p != nil {
			return p
		}
	}
	// Unidentified mod artwork stays a neutral placeholder instead of an
	// author profile image (which is especially misleading for multiple mods).
	return nil
}
