package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
)

type RepoInfo struct {
	FullName          string `json:"full_name"`
	Avatar            string `json:"avatar_url"`
	Name, Description string
	Fork, Archived    bool
	Owner             struct {
		Avatar string `json:"avatar_url"`
	}
	DefaultBranch string `json:"default_branch"`
}

var cleanName = regexp.MustCompile(`[^a-z0-9]+`)
var versionSuffix = regexp.MustCompile(`(?i)[-_. ]v?[0-9]+(?:[._-][0-9]+)*(?:[-_.]?(?:alpha|beta|rc)[0-9]*)?$`)

func normalized(s string) string { return cleanName.ReplaceAllString(strings.ToLower(s), "") }
func searchName(rel string) string {
	s := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	return versionSuffix.ReplaceAllString(s, "")
}
func candidateRepos(name string, repos []RepoInfo) []RepoInfo {
	needle := normalized(name)
	if len(needle) < 3 {
		return nil
	}
	type scored struct {
		r     RepoInfo
		score int
	}
	var all []scored
	for _, r := range repos {
		if !repoPattern.MatchString(r.FullName) || r.Archived {
			continue
		}
		n := normalized(r.Name)
		if n != needle && !strings.Contains(n, needle) {
			continue
		}
		ctx := normalized(r.Name + " " + r.Description)
		gta := strings.Contains(ctx, "gtavi") || strings.Contains(ctx, "gta6") || strings.Contains(ctx, "grandtheftautovi") || strings.Contains(ctx, "grandtheftauto6") || strings.Contains(ctx, "vodka") || strings.Contains(ctx, "larpcity") || strings.Contains(ctx, "vicehook")
		if !gta {
			continue
		}
		s := 10
		if n == needle {
			s += 10
		}
		if !r.Fork {
			s += 3
		}
		all = append(all, scored{r, s})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	var out []RepoInfo
	for _, v := range all {
		out = append(out, v.r)
		if len(out) == 3 {
			break
		}
	}
	return out
}
func matchAsset(a Asset, b []byte, localHash string, aliases []string) (string, bool) {
	isAlias := func(n string) bool {
		for _, v := range aliases {
			if strings.EqualFold(path.Base(n), v) {
				return true
			}
		}
		return false
	}
	if !strings.HasSuffix(strings.ToLower(a.Name), ".zip") {
		if isAlias(a.Name) && ((a.Digest != "" && strings.EqualFold(a.Digest, "sha256:"+localHash)) || (len(b) > 0 && hash(b) == localHash)) {
			return "*", true
		}
		return "", false
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil || len(z.File) > 5000 {
		return "", false
	}
	matched := ""
	var expanded uint64
	for _, f := range z.File {
		if !isAlias(f.Name) || !relOK(f.Name) || !f.Mode().IsRegular() {
			continue
		}
		if f.UncompressedSize64 > 32<<20 {
			continue
		}
		expanded += f.UncompressedSize64
		if expanded > 64<<20 {
			return "", false
		}
		r, e := f.Open()
		if e != nil {
			continue
		}
		v, e := io.ReadAll(io.LimitReader(r, (32<<20)+1))
		r.Close()
		if e == nil && len(v) <= 32<<20 && hash(v) == localHash {
			if matched != "" {
				return "", false
			}
			matched = f.Name
		}
	}
	return matched, matched != ""
}
func releases(ctx context.Context, repo string) ([]Release, error) {
	var rs []Release
	if !validRepo(repo) {
		return nil, fail("Invalid repo")
	}
	b, e := fetchContext(ctx, apiRepo(repo)+"/releases?per_page=12", 8<<20)
	if e == nil {
		e = json.Unmarshal(b, &rs)
	}
	return rs, e
}
