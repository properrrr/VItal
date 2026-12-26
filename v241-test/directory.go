package main

import (
	"context"
	"encoding/json"
	"path"
	"regexp"
	"strings"
)

const directoryURL = "https://raw.githubusercontent.com/CrumbleCode/aVIary-registry/published/index.json"
const directorySource = "aVIary directory (reported version)"

var directorySlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,79}$`)

// Decode only identity, version and literal installed-file metadata. Ignore
// assets, external homepages (except validated GitHub repo names), scripts,
// images, build recipes, and installer instructions. Never download a mod
// through this registry or allow it to supply an arbitrary URL.
type directoryInstall struct{ From, To string }
type directoryVersion struct {
	Version string
	Install []directoryInstall
}
type directoryEntry struct {
 hub string
	ID, Name, Kind, Homepage string
	Versions                 []directoryVersion
}
type directoryIndex struct {
	Schema int
	Mods   []directoryEntry
}

func parseDirectory(b []byte) []directoryEntry {
	var index directoryIndex
	if len(b) > 4<<20 || json.Unmarshal(b, &index) != nil || index.Schema != 1 || len(index.Mods) > 1500 {
		return nil
	}
	var out []directoryEntry
	for _, m := range index.Mods {
		if m.Kind != "mod" || !directorySlug.MatchString(m.ID) || len(m.Versions) > 300 {
			continue
		}
		m.hub=hubRepo(m.Homepage)
 m.Homepage = repoFromLink(m.Homepage) // discard non-GitHub URLs entirely
		if len(m.Name) > 160 {
			m.Name = ""
		}
		out = append(out, m)
	}
	return out
}

func directoryPage(id string) string {
	if !directorySlug.MatchString(id) {
		return ""
	}
	return "https://aviary.at/mods/" + id + "/"
}

// A literal install rule is read only as evidence of a filename. Never
// interpret globs, commands, virtual paths or installation directives.
func directoryFile(i directoryInstall) string {
	if !relOK(i.From) || strings.ContainsAny(i.From, "*?[]{}") {
		return ""
	}
	name := path.Base(i.From)
	ext := strings.ToLower(path.Ext(name))
	if ext != ".asi" && ext != ".dll" && ext != ".lua" && ext != ".luau" {
		return ""
	}
	var dest string
	switch {
	case strings.HasPrefix(i.To, "{mods}/"):
		dest = "mods/" + strings.TrimPrefix(i.To, "{mods}/")
	case strings.HasPrefix(i.To, "{exe}/"):
		dest = strings.TrimPrefix(i.To, "{exe}/")
	default:
		return ""
	}
	if !strings.HasSuffix(dest, "/") {
		return ""
	}
	dest += name
	if !relOK(dest) || strings.ContainsAny(dest, "*?[]{}") {
		return ""
	}
	return strings.ToLower(dest)
}

func directoryMatches(r Row, entries []directoryEntry) []*directoryEntry {
	if r.Kind != "mod" {
		return nil
	}
	rel := strings.TrimPrefix(strings.ToLower(r.Rel), "bin/")
	name := normalized(searchName(r.Rel))
	var out []*directoryEntry
	for i := range entries {
		m := &entries[i]
		if r.Repo != "" && !strings.EqualFold(r.Repo, m.Homepage) {
			continue
		}
		found := false
		for _, v := range m.Versions {
			for _, recipe := range v.Install {
				f := directoryFile(recipe)
				if f == "" {
					continue
				}
				// Exact installed path wins; allow the same literal basename
				// in another scanned folder only for exact mod identity.
				if f == rel || (path.Base(f) == path.Base(rel) && (name == normalized(m.ID) || name == normalized(m.Name))) {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if found {
			out = append(out, m)
		}
	}
	return out
}

func directoryLatest(m *directoryEntry, includePre bool) (string, bool) {
	stable, preview := "", ""
	for _, v := range m.Versions {
		p, ok := parseVersion(v.Version)
		if !ok {
			continue
		}
		var best *string
		switch p.qualifier {
		case "":
			best = &stable
		case "alpha", "beta", "rc":
			best = &preview
		default:
			continue
		}
		if *best == "" {
			*best = v.Version
			continue
		}
		if c, ok := compareVersion(v.Version, *best); ok && c > 0 {
			*best = v.Version
		}
	}
	if !includePre {
		if stable != "" {
			return stable, false
		}
		return preview, preview != ""
	}
	if stable == "" {
		return preview, false
	}
	if preview != "" {
		if c, ok := compareVersion(preview, stable); ok && c > 0 {
			return preview, false
		}
	}
	return stable, false
}

func (b *checkBudget) directory(ctx context.Context) []directoryEntry {
	if !b.directoryLoaded {
		b.directoryLoaded = true
		raw, e := fetchContext(ctx, directoryURL, 4<<20)
		if e == nil {
			b.directoryEntries = parseDirectory(raw)
		}
	}
	return b.directoryEntries
}

// GitHub remains authoritative. A directory result is an explicitly labeled
// fallback for a uniquely matched installed filename, not a verified release.
func applyDirectory(root string, r *Row, entries []directoryEntry, cfg Settings) bool {
	matches := directoryMatches(*r, entries)
	if len(matches) != 1 {
		return false
	}
	m := matches[0]
	latest, previewOnly := directoryLatest(m, cfg.IncludePre)
	if latest == "" {
		return false
	}
	r.DirectoryID = m.ID
	r.Source = directorySource
	r.Latest = latest
	r.Link = directoryPage(m.ID)
	identity := normalized(searchName(r.Rel))
	trusted := r.Confirmed || (r.Repo != "" && strings.EqualFold(r.Repo, m.Homepage)) || (len(identity) >= 4 && (identity == normalized(m.ID) || identity == normalized(m.Name)))
	r.Confirmed = trusted
	r.Update = false
	if f, e := target(root, r.Rel); e == nil {
		r.LocalHash, _ = fileHash(f)
	}
	markStatus(r, trusted)
	if !trusted && r.Status == "Possible update / review repo" {
		r.Status = "Possible update / review directory"
	}
	if !trusted && r.Status == "Review repository" {
		r.Status = "Review directory match"
	}
	if previewOnly {
		r.Update = false
		r.Status = "Preview only / enable prereleases"
	}
	// Windows file version resources can suppress a prerelease suffix.
	// markStatus already leaves equal numeric base/channel differences unclear.
	if r.Installed == "Unknown" || r.Installed == "" {
		r.Update = false
		r.Status = "Version unknown / directory"
	}
	if r.Evidence != "" {
		r.Evidence += " | "
	}
	r.Evidence += "Latest version reported by aVIary; release files not verified"
	return true
}
