package main

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const catalogURL = "https://portwatchvi.com/mods"

type CatalogEntry struct{ Repo, Slug, Title string }
type CatalogCache struct {
	Updated time.Time
	Entries []CatalogEntry
}

// Only public article metadata is used. No JavaScript, installer, script or
// download URL from a directory is executed or passed to the update engine.
var articleRE = regexp.MustCompile(`(?is)<article\b(?:[^>"']|"[^"]*"|'[^']*')*>.*?</article\s*>`)
var articleOpenRE = regexp.MustCompile(`(?is)^<article\b(?:[^>"']|"[^"]*"|'[^']*')*>`)
var titleAnchorRE = regexp.MustCompile(`(?is)<h3\b[^>]*>\s*<a\b([^>]*)>(.*?)</a>`)
var sourceAttrRE = regexp.MustCompile(`(?i)(?:^|\s)data-source(?:\s|=|$)`)
var hrefRE = regexp.MustCompile(`(?is)(?:^|\s)href\s*=\s*(?:"([^"]*)"|'([^']*)')`)
var tagRE = regexp.MustCompile(`<[^>]+>`)
var attrRE = regexp.MustCompile(`(?is)\b(data-repo|data-entry|data-index)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

func repoFromLink(raw string) string {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 {
		return ""
	}
	repo := strings.TrimSuffix(strings.Join(parts, "/"), ".git")
	if !repoPattern.MatchString(repo) || parts[0] == "." || parts[1] == "." || parts[0] == ".." || parts[1] == ".." {
		return ""
	}
	return repo
}
func repoFromSourceLink(raw string) string {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) == 2 {
		return repoFromLink(raw)
	}
	if len(parts) >= 3 && parts[2] == "releases" {
		if len(parts) == 3 || (len(parts) == 4 && parts[3] == "latest") || (len(parts) >= 5 && (parts[3] == "tag" || parts[3] == "download")) {
			return repoFromLink("https://" + u.Host + "/" + parts[0] + "/" + parts[1])
		}
	}
	return ""
}
func parseCatalog(b []byte) []CatalogEntry {
	var entries []CatalogEntry
	seen := map[string]bool{}
	for _, card := range articleRE.FindAll(b, 1500) {
		a := map[string]string{}
		for _, m := range attrRE.FindAllSubmatch(articleOpenRE.Find(card), -1) {
			v := m[2]
			if len(v) == 0 {
				v = m[3]
			}
			a[strings.ToLower(string(m[1]))] = html.UnescapeString(string(v))
		}
		repo := repoFromLink(a["data-repo"])
		slug := a["data-entry"]
		title := a["data-index"]
		// Compact catalog cards expose the canonical source on the title anchor.
		// Do not use arbitrary links to dependencies, authors, or other mods in the card.
		if m := titleAnchorRE.FindSubmatch(card); len(m) > 0 {
			title = html.UnescapeString(tagRE.ReplaceAllString(string(m[2]), ""))
			if repo == "" && sourceAttrRE.Match(m[1]) {
				if h := hrefRE.FindSubmatch(m[1]); len(h) > 0 {
					v := h[1]
					if len(v) == 0 {
						v = h[2]
					}
					repo = repoFromSourceLink(html.UnescapeString(string(v)))
				}
			}
		}
		if repo == "" || slug == "" || len(slug) > 120 || seen[strings.ToLower(repo)] {
			continue
		}
		seen[strings.ToLower(repo)] = true
		if len(title) > 240 {
			title = title[:240]
		}
		entries = append(entries, CatalogEntry{Repo: repo, Slug: slug, Title: title})
	}
	return entries
}
func cachedCatalog(ctx context.Context) []CatalogEntry {
	f := filepath.Join(data, "catalog", "portwatch.json")
	var c CatalogCache
	_ = load(f, &c)
	c.Entries = githubCatalogEntries(c.Entries)
	if len(c.Entries) > 0 && time.Since(c.Updated) < 24*time.Hour {
		return c.Entries
	}
	// Separate restricted HTTP client: existing GitHub download allow-list stays unchanged.
	hc := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || r.URL.Scheme != "https" || r.URL.Host != "portwatchvi.com" || r.URL.User != nil {
			return fail("Untrusted catalog redirect")
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", catalogURL, nil)
	if e != nil {
		return c.Entries
	}
	req.Header.Set("User-Agent", "VItal/"+version+" (repository discovery)")
	res, e := hc.Do(req)
	if e != nil {
		return c.Entries
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return c.Entries
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if e != nil || len(b) > 4<<20 {
		return c.Entries
	}
	entries := parseCatalog(b)
	if len(entries) == 0 {
		return c.Entries
	}
	c = CatalogCache{Updated: time.Now(), Entries: entries}
	_ = save(f, c)
	return entries
}

// Explicit aliases verified in original project documentation. These are
// suggestions only, except the separately curated Achievements update recipe.
var filenameRepos = map[string]string{
	"carswap.dll":            "robin00795/gta6-real-car-logos",
	"kerosene.asi":           "ACDevkit/Kerosene",
	"menyoodx12.dll":         "joeplenty/menyoo-dx12",
	"vi_radio.asi":           "c4k3ss/GTA-VI-Spotify-Radio",
	"vi_radio.dll":           "c4k3ss/GTA-VI-Spotify-Radio",
	"vibrant.asi":            "properrrr/VIbrant",
	"vanity.asi":             "properrrr/VanIty",
	"achievements.dll":       "Sumo1433/SumoNoir-Achievements",
	"local_achievements.dll": "Kindeeer/local-achievements",
	"vise-menu.asi":          "letilav0/VISE",
	"vise-luau.asi":          "letilav0/VISE",
	"vise-vfs.asi":           "letilav0/VISE",
	"vise-mnk.asi":           "letilav0/VISE",
	"vise-console.asi":       "letilav0/VISE",
}

func catalogCandidates(rel string, entries []CatalogEntry) []string {
	if repo := filenameRepos[strings.ToLower(path.Base(rel))]; repo != "" {
		return []string{repo}
	}
	name := normalized(searchName(rel))
	if len(name) < 4 {
		return nil
	}
	type item struct {
		Repo  string
		Score int
	}
	var matches []item
	seen := map[string]bool{}
	for _, ent := range entries {
		if !validRepo(ent.Repo) || seen[strings.ToLower(ent.Repo)] {
			continue
		}
		slug := normalized(ent.Slug)
		repo := normalized(path.Base(ent.Repo))
		score := 0
		if name == slug || name == repo {
			score = 100
		} else if len(name) >= 5 && (strings.Contains(repo, name) || strings.Contains(slug, name)) {
			score = 60
		}
		if score == 0 {
			continue
		}
		// A descriptive catalog title is context rather than sufficient evidence.
		if strings.Contains(normalized(ent.Title), name) {
			score += 2
		}
		seen[strings.ToLower(ent.Repo)] = true
		matches = append(matches, item{ent.Repo, score})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].Repo < matches[j].Repo
		}
		return matches[i].Score > matches[j].Score
	})
	var out []string
	for _, m := range matches {
		out = append(out, m.Repo)
		if len(out) >= 5 {
			break
		}
	}
	return out
}

// Legacy catalog caches may contain unsupported providers. Retain only
// GitHub repository identifiers before matching or displaying candidates.
func githubCatalogEntries(entries []CatalogEntry) []CatalogEntry {
	out := make([]CatalogEntry, 0, len(entries))
	for _, entry := range entries {
		if validRepo(entry.Repo) {
			out = append(out, entry)
		}
	}
	return out
}
