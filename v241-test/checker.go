package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Row struct {
 Hub string
 HubManual bool
	Rel, Name, Kind, Repo, Source, Installed, Latest, Status, Link, Evidence string
	DirectoryID                                                              string
	Fingerprint, LocalHash, Meta                                             string
	Candidates                                                               []string
	PackageFiles                                                             []string
	Icon                                                                     []byte
	Confirmed, Update, Fork, ForkChecked                                     bool
	ForkCheckedAt                                                            time.Time
	IdentityGroup                                                            string
	IdentityAttempt                                                          time.Time
}
type Settings struct {
 UseHub bool
	Runner           string
	Profiles         []RunnerProfile
	IncludePre, Deep bool
	DarkMode         bool
	Language         string
	Mappings         map[string]string
}
type legacySettings struct {
	Profiles []struct{ ID, Path string }
	Custom   []struct{ Repo, Destination string }
}
type CachedResult struct {
	Row       Row
	Time      time.Time
	Pre, Deep bool
}
type App struct {
	mu             sync.Mutex
	cfg            Settings
	rows           []Row
	root, progress string
	busy           bool
	scanProgress   ScanProgress
	cancel         context.CancelFunc
	cache          map[string]CachedResult
	sharedReleases map[string]sharedRelease
}

func initApp() (*App, func(), error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, nil, e
	}
	// Checker data is stored outside the runner; only consented application self-update can replace the VItal EXE at its current location.
	legacyData := filepath.Join(filepath.Dir(exe), "VItal-data")
	dir, e := os.UserConfigDir()
	if e != nil {
		return nil, nil, e
	}
	data = filepath.Join(dir, "VItal", "checker-data")
	if e = os.MkdirAll(data, 0700); e != nil {
		return nil, nil, e
	}
	done, e := lockInstance(filepath.Join(data, "checker.lock"))
	if e != nil {
		return nil, nil, fail("VItal checker is already open or its data folder is unavailable")
	}
	a := &App{cfg: Settings{Deep: true, Mappings: map[string]string{}}, cache: map[string]CachedResult{}, progress: "Select your runner to check installed mods."}
	f := filepath.Join(data, "checker-settings.json")
	if _, e := os.Stat(f); os.IsNotExist(e) {
		var old legacySettings
		_ = load(filepath.Join(legacyData, "settings.json"), &old)
		if len(old.Profiles) > 0 {
			a.cfg.Runner = old.Profiles[0].Path
			for _, p := range old.Profiles {
				a.cfg.Profiles = append(a.cfg.Profiles, RunnerProfile{Path: p.Path})
			}
		}
		// Old recipes are consulted only as repository hints. No old installer state is executed.
		for _, m := range old.Custom {
			if relOK(m.Destination) && repoPattern.MatchString(m.Repo) {
				a.cfg.Mappings[strings.ToLower(m.Destination)] = m.Repo
			}
		}
	} else if e := load(f, &a.cfg); e != nil {
		done()
		return nil, nil, e
	}
	if a.cfg.Mappings == nil {
		a.cfg.Mappings = map[string]string{}
	}
	// Keep runner/preferences and valid GitHub associations. Drop legacy
	// non-GitHub mappings before they can be used after updating VItal.
	for k, repo := range a.cfg.Mappings {
		if !validRepo(repo) && hubRepo(repo)=="" {
			delete(a.cfg.Mappings, k)
		}
	}
	normalizeProfiles(&a.cfg)
	boundedJSON(filepath.Join(data, "checker-cache-v2.2.3.json"), 32<<20, &a.cache)
	if a.cache == nil {
		a.cache = map[string]CachedResult{}
	}
	for k, entry := range a.cache {
		if !safeCacheResult(entry.Row) {
			delete(a.cache, k)
			continue
		}
		entry.Row.Status = normalizeVersionStatus(entry.Row.Status)
		a.cache[k] = entry
	}
	return a, done, nil
}
func runnerKind(root string) string {
	for _, v := range []struct{ file, kind string }{{"vodka-continued.exe", "VODKA Continued"}, {"vodka_continued.exe", "VODKA Continued"}, {"bin/vodka-continued.exe", "VODKA Continued"}, {"vodka.exe", "VODKA"}, {"bin/vodka.exe", "VODKA"}, {"bin/larp.exe", "LarpCity / MiniXS"}, {"larp.exe", "LarpCity / MiniXS"}} {
		if f, e := target(root, v.file); e == nil {
			if st, e := os.Stat(f); e == nil && st.Mode().IsRegular() {
				return v.kind
			}
		}
	}
	return ""
}
func runnerRoot(raw string) (string, error) {
	p, e := filepath.Abs(strings.Trim(strings.TrimSpace(raw), "\""))
	if e != nil || raw == "" {
		return "", fail("Choose a runner folder")
	}
	p, e = filepath.EvalSymlinks(p)
	if e != nil {
		return "", e
	}
	if st, e := os.Stat(p); e != nil || !st.IsDir() {
		return "", fail("Choose a folder")
	}
	switch strings.ToLower(filepath.Base(p)) {
	case "mods", "plugins", "scripts":
		parent := filepath.Dir(p)
		if strings.EqualFold(filepath.Base(parent), "bin") {
			parent = filepath.Dir(parent)
		}
		if runnerKind(parent) != "" || hasFolders(parent) {
			p = parent
		}
	case "bin":
		if runnerKind(filepath.Dir(p)) != "" || hasFolders(filepath.Dir(p)) {
			p = filepath.Dir(p)
		}
	}
	if runnerKind(p) == "" && !hasFolders(p) {
		return "", fail("Select a runner containing mods, plugins or scripts")
	}
	return p, nil
}
func hasFolders(p string) bool {
	for _, v := range []string{"mods", "plugins", "scripts", "bin/mods", "bin/plugins", "bin/scripts"} {
		if f, e := target(p, v); e == nil {
			if st, e := os.Stat(f); e == nil && st.IsDir() {
				return true
			}
		}
	}
	return false
}
func fileHash(f string) (string, error) {
	st, e := os.Stat(f)
	if e != nil {
		return "", e
	}
	if !st.Mode().IsRegular() || st.Size() > 64<<20 {
		return "", fail("File exceeds hash limit")
	}
	r, e := os.Open(f)
	if e != nil {
		return "", e
	}
	defer r.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(r, (64<<20)+1))
	if e != nil || n > 64<<20 {
		return "", fail("Cannot hash file")
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

var headerVersion = regexp.MustCompile(`(?i)^\s*--+\s*@?version\s*[:= ]\s*([vV]?[0-9]+(?:\.[0-9]+){1,3}(?:[-+][A-Za-z0-9.-]+)?)\s*$`)
var codeVersion = regexp.MustCompile(`(?i)^\s*(?:local\s+)?(?:VERSION|MOD_VERSION|PLUGIN_VERSION)\s*=\s*["']([vV]?[0-9]+(?:\.[0-9]+){1,3}(?:[-+][A-Za-z0-9.-]+)?)["']\s*;?\s*(?:--.*)?$`)
var headerRepo = regexp.MustCompile(`(?i)^\s*--+\s*@?(?:repo|repository|github)\s*[:= ]\s*(https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)\s*$`)

func scriptMetadata(f string) (string, string) {
	r, e := os.Open(f)
	if e != nil {
		return "", ""
	}
	defer r.Close()
	sc := bufio.NewScanner(io.LimitReader(r, 32<<10))
	sc.Buffer(make([]byte, 4096), 32<<10)
	v, repo := "", ""
	conflict := false
	repoConflict := false
	for i := 0; i < 80 && sc.Scan(); i++ {
		line := strings.TrimPrefix(sc.Text(), "\ufeff")
		m := headerVersion.FindStringSubmatch(line)
		if len(m) == 0 {
			m = codeVersion.FindStringSubmatch(line)
		}
		if len(m) > 0 {
			if v != "" && v != m[1] {
				conflict = true
			}
			v = m[1]
		}
		if m := headerRepo.FindStringSubmatch(line); len(m) > 0 {
			n := repoFromLink(m[1])
			if repo != "" && !strings.EqualFold(repo, n) {
				repoConflict = true
			}
			repo = n
		}
	}
	if conflict {
		v = ""
	}
	if repoConflict {
		repo = ""
	}
	return v, repo
}
func isScript(rel string) bool {
	e := strings.ToLower(path.Ext(rel))
	return e == ".lua" || e == ".luau"
}
func scan(root string, mappings map[string]string) ([]Row, string) {
	all := map[string]Row{}
	count := 0
	var warnings []string
	add := func(rel, f string, st os.FileInfo) {
		defer func() {
			if v := recover(); v != nil {
				logRecovered("scan file "+rel, v)
				warnings = append(warnings, path.Base(rel)+": inspection failed")
			}
		}()
		fresh, e := os.Lstat(f)
		if e != nil || !fresh.Mode().IsRegular() || isReparse(fresh) {
			return
		}
		st = fresh
		key := strings.ToLower(rel)
		if _, ok := all[key]; ok {
			return
		}
		ext := strings.ToLower(path.Ext(rel))
		if ext != ".asi" && ext != ".dll" && !isScript(rel) {
			return
		}
		r := Row{Rel: rel, Name: searchName(rel), Kind: "mod", Installed: "Unknown", Latest: "—", Status: "Pending", Fingerprint: fmt.Sprintf("%d:%d", st.Size(), st.ModTime().UnixNano())}
		if strings.EqualFold(path.Base(rel), "carswap.dll") {
			r.Name = "Real Car Logos (Carswap)"
		}
		if c, ok := component(rel); ok {
			r.Kind = "dependency"
			r.Name = c.Name
			r.Repo = c.Repo
			r.Status = "Dependency / local only"
			if isVISECore(rel) {
				r.Kind = "mod"
				r.Confirmed = true
				r.Source = "Known VISE framework core"
				r.Status = "Pending"
			}
		}
		if hustleKnownPart(rel) {
			r.Repo = hustleRepo
			if isHustleMain(rel) {
				r.Name = "VICEHUSTLING"
				r.Confirmed = true
				r.Source = "Known VICEHUSTLING script package"
				r.Fingerprint += hustleFingerprint(root, rel)
			} else {
				r.Kind = "dependency"
				r.Name = "VICEHUSTLING / " + path.Base(rel)
				r.Status = "Dependency / local only"
			}
		}
		if disabledPath(rel) {
			r.Kind = "other"
			r.Status = "Disabled / not checked"
		}
		if r.Kind == "mod" && !isVISECore(rel) && otherFile(rel) {
			r.Kind = "other"
			r.Status = "Unclassified / not checked"
		}
		scriptPath := strings.TrimPrefix(key, "bin/")
		if r.Kind == "mod" && (strings.HasPrefix(scriptPath, "scripts/stdlib/") || strings.HasPrefix(scriptPath, "scripts/lib/") || strings.HasPrefix(scriptPath, "scripts/examples/") || strings.HasPrefix(scriptPath, "scripts/tests/")) {
			r.Kind = "other"
			r.Status = "Script helper / not checked"
		}
		v := mappings[strings.ToLower(root)+"|"+key]
		if v == "" {
			v = mappings[key]
		}
		if validRepo(v) && !isVISECore(rel) && !isHustleMain(rel) && r.Kind != "dependency" && !disabledPath(rel) {
			r.Kind = "mod"
			r.Repo = v
			r.Confirmed = true
			r.Source = "User-confirmed repository"
			r.Status = "Pending"
		}
		if isScript(rel) {
			var repo string
			r.Meta, repo = scriptMetadata(f)
			if r.Repo == "" && repo != "" && r.Kind == "mod" {
				r.Repo = repo
				r.Source = "Script header"
			}
		}
		if !isScript(rel) {
			r.Meta = embeddedVersion(f)
		}
		if r.Meta != "" {
			r.Installed = r.Meta
			r.Evidence = "Local file metadata"
		}
		if r.Kind == "mod" && r.Repo == "" {
			if repo := filenameRepos[strings.ToLower(path.Base(rel))]; repo != "" {
				r.Repo = repo
				r.Confirmed = true
				r.Source = "Known filename"
			}
		}
		if r.Kind == "mod" && isVISECore(rel) {
			applyVISEManifest(root, &r)
		}
		if r.Kind == "mod" && !isVISECore(rel) && !isScript(rel) && r.Meta == "" {
			if v := binaryBannerVersion(f, rel, r.Repo); v != "" {
				r.Meta = v
				r.Installed = v
				r.Evidence = bannerEvidence
			}
		}
		if r.Repo != "" && r.Kind == "mod" {
			r.Link = releaseIndex(r.Repo)
		}
		if r.Kind == "mod" && strings.EqualFold(r.Repo, carSwapRepo) && strings.EqualFold(path.Base(rel), "carswap.dll") {
			r.LocalHash, _ = fileHash(f)
			r.Fingerprint += carPackageFingerprint(root, r)
		}
		all[key] = r
	}
	for _, folder := range []string{"mods", "plugins", "scripts", "bin/mods", "bin/plugins", "bin/scripts"} {
		dir, e := target(root, folder)
		if e != nil {
			warnings = append(warnings, folder+": "+e.Error())
			continue
		}
		if _, e = os.Stat(dir); os.IsNotExist(e) {
			continue
		}
		e = filepath.WalkDir(dir, func(f string, d fs.DirEntry, e error) error {
			if e != nil {
				if os.IsNotExist(e) {
					return nil
				}
				warnings = append(warnings, folder+": "+e.Error())
				return nil
			}
			count++
			if count > 10000 {
				return fail("Scan limited to 10,000 entries")
			}
			st, e := d.Info()
			if e != nil {
				if !os.IsNotExist(e) {
					warnings = append(warnings, folder+": "+e.Error())
				}
				return nil
			}
			if st.Mode()&os.ModeSymlink != 0 || isReparse(st) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() || !st.Mode().IsRegular() {
				return nil
			}
			rel, e := filepath.Rel(root, f)
			if e == nil {
				rel = filepath.ToSlash(rel)
				if relOK(rel) {
					add(rel, f, st)
				}
			}
			return nil
		})
		if e != nil {
			warnings = append(warnings, folder+": "+e.Error())
		}
		if count > 10000 {
			break
		}
	}
	for name := range supportComponents {
		for _, prefix := range []string{"", "bin/"} {
			rel := prefix + name
			if f, e := target(root, rel); e == nil {
				if st, e := os.Stat(f); e == nil && st.Mode().IsRegular() {
					add(rel, f, st)
				}
			}
		}
	}
	rows := make([]Row, 0, len(all))
	for _, r := range all {
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return strings.ToLower(rows[i].Rel) < strings.ToLower(rows[j].Rel) })
	return rows, strings.Join(warnings, "; ")
}

var numericVersion = regexp.MustCompile(`(?i)^v?([0-9]+(?:\.[0-9]+){1,3})(?:-([a-z]+)(?:[.-]?([0-9]+))?)?(?:\+[a-z0-9.-]+)?$`)

type parsedVersion struct {
	n         [4]int
	qualifier string
	qn        int
}

func parseVersion(s string) (parsedVersion, bool) {
	m := numericVersion.FindStringSubmatch(strings.TrimSpace(s))
	var v parsedVersion
	if len(m) == 0 {
		return v, false
	}
	for i, part := range strings.Split(m[1], ".") {
		n, e := strconv.Atoi(part)
		if e != nil || n > 1000000 {
			return v, false
		}
		v.n[i] = n
	}
	v.qualifier = strings.ToLower(m[2])
	if m[3] != "" {
		n, e := strconv.Atoi(m[3])
		if e != nil {
			return v, false
		}
		v.qn = n
	}
	return v, true
}
func compareVersion(a, b string) (int, bool) {
	x, ok := parseVersion(a)
	y, ok2 := parseVersion(b)
	if !ok || !ok2 {
		return 0, false
	}
	rank := map[string]int{"alpha": 1, "beta": 2, "rc": 3, "": 4}
	_, knownX := rank[x.qualifier]
	_, knownY := rank[y.qualifier]
	if (!knownX || !knownY) && x.qualifier != y.qualifier {
		return 0, false
	}
	for i := 0; i < 4; i++ {
		if x.n[i] < y.n[i] {
			return -1, true
		}
		if x.n[i] > y.n[i] {
			return 1, true
		}
	}
	if x.qualifier != y.qualifier {
		if rank[x.qualifier] < rank[y.qualifier] {
			return -1, true
		}
		return 1, true
	}
	if x.qn < y.qn {
		return -1, true
	}
	if x.qn > y.qn {
		return 1, true
	}
	return 0, true
}
func releasePage(repo, tag string) string {
	if !validRepo(repo) || tag == "" {
		return ""
	}
	return releaseIndex(repo) + "/tag/" + url.PathEscape(tag)
}
func chooseLatest(rs []Release, pre bool) (Release, bool) {
	// GitHub releases list is ordered newest first by creation. Compare publication date
	// to account for previously drafted releases; never pick drafts.
	var newest, stable Release
	for _, r := range rs {
		if r.Draft || r.Tag == "" {
			continue
		}
		if newest.Tag == "" || r.Published > newest.Published {
			newest = r
		}
		if !r.Prerelease && (stable.Tag == "" || r.Published > stable.Published) {
			stable = r
		}
	}
	if !pre && stable.Tag != "" {
		return stable, true
	}
	return newest, newest.Tag != ""
}

const versionMatchesStatus = "Version matches"

// Migrate display text only; retain the existing verification and update flags.
func normalizeVersionStatus(status string) string {
	if status == "Same version / channel unclear" {
		return versionMatchesStatus
	}
	return status
}

func markStatus(r *Row, trusted bool) {
	if r.Latest == "" || r.Latest == "—" {
		r.Status = "No published release"
		return
	}
	if r.Installed == "" || r.Installed == "Unknown" {
		r.Status = "Version unknown"
		if !trusted {
			r.Status = "Version unknown / review repo"
		}
		return
	}
	if r.Installed == r.Latest && trusted {
		r.Status = "Up to date"
		return
	}
	if customBannerStatus(r, trusted) {
		return
	}
	cmp, ok := compareVersion(r.Installed, r.Latest)
	if !ok {
		r.Status = "Compare releases"
		return
	}
	if !trusted {
		if cmp < 0 {
			r.Status = "Possible update / review repo"
		} else {
			r.Status = "Review repository"
		}
		return
	}
	local, lok := parseVersion(r.Installed)
	remote, rok := parseVersion(r.Latest)
	if lok && rok && r.Evidence == "Local file metadata" && local.n == remote.n && local.qualifier == "" && remote.qualifier != "" {
		r.Status = versionMatchesStatus
		return
	}
	switch {
	case cmp < 0:
		r.Status = "↑ UPDATE AVAILABLE"
		r.Update = true
	case cmp == 0:
		r.Status = "Up to date"
	default:
		if lok && rok && local.qualifier != "" && remote.qualifier == "" && (local.qualifier == "alpha" || local.qualifier == "beta" || local.qualifier == "rc") {
			r.Status = "Preview ahead of stable"
		} else if r.Evidence == "Local file metadata" {
			r.Status = "Local version higher / verify"
		} else {
			r.Status = "Newer than listed release"
		}
	}
}
func findRepo(ctx context.Context, r *Row, entries []CatalogEntry) {
	if validRepo(r.Repo) {
		return
	}
	if r.Repo != "" {
		r.Repo, r.Source, r.Link = "", "", ""
		r.Confirmed = false
	}
	r.Candidates = nil
	candidates := catalogCandidates(r.Rel, entries)
	if len(candidates) > 0 {
		r.Candidates = candidates
		if len(candidates) == 1 {
			r.Repo = candidates[0]
			r.Source = "PortWatch catalog suggestion"
		}
		return
	}
	findRepoForReplacement(ctx, r)
}

func findRepoForReplacement(ctx context.Context, r *Row) {
	name := searchName(r.Rel)
	if len(normalized(name)) < 3 {
		return
	}
	var x struct{ Items []RepoInfo }
	b, e := fetchContext(ctx, "https://api.github.com/search/repositories?per_page=30&q="+url.QueryEscape(name+" in:name,description"), 2<<20)
	if e == nil {
		e = json.Unmarshal(b, &x)
	}
	if e == nil {
		for _, v := range candidateRepos(name, x.Items) {
			r.Candidates = append(r.Candidates, v.FullName)
		}
	}
	if len(r.Candidates) == 1 {
		r.Repo = r.Candidates[0]
		r.Source = "GitHub search suggestion"
	}
	if len(r.Candidates) == 0 && e != nil {
		r.Status, r.Evidence = githubFailure(e)
	}

}
func aliasesFor(rel string) []string {
	base := path.Base(rel)
	out := []string{base}
	if strings.EqualFold(base, "menyoodx12.dll") {
		out = append(out, "dxgi.dll")
	}
	if strings.EqualFold(base, "vi_radio.dll") {
		out = append(out, "vi_radio.asi")
	}
	return out
}
func assetCandidate(a Asset, aliases []string) bool {
	if strings.EqualFold(path.Ext(a.Name), ".zip") {
		n := strings.ToLower(a.Name)
		return !strings.Contains(n, "source") && !strings.Contains(n, "sdk") && !strings.Contains(n, "linux") && !strings.Contains(n, "debug")
	}
	for _, name := range aliases {
		if strings.EqualFold(a.Name, name) {
			return true
		}
	}
	return false
}

type checkBudget struct {
 hub hubScan
	bytes                              int64
	assets                             map[string][]byte
	ranges                             map[string]*zip.Reader
	repo                               map[string][]Release
	errors                             map[string]error
	icons                              map[string][]byte
	discovery                          *discoveryIndex
	directoryLoaded                    bool
	directoryEntries                   []directoryEntry
	forkLists                          map[string][]string
	forkSearches                       int
	forkBytes                          int64
	forkInitialized                    bool
	registry                           []modRegistryEntry
	identity                           identityLedger
	identityLoaded                     bool
	identityRequests, identitySearches int
	sharedReleases                     map[string]sharedRelease
	forceReleases                      bool
}

func (b *checkBudget) match(ctx context.Context, r Row, rs []Release, deep bool) (string, bool) {
	if r.LocalHash == "" {
		return "", false
	}
	aliases := aliasesFor(r.Rel)
	matches := map[string]bool{}
	attempts := 0
	for _, rel := range rs {
		if rel.Draft {
			continue
		}
		for _, a := range rel.Assets {
			if !assetCandidate(a, aliases) {
				continue
			}
			if _, ok := matchAsset(a, nil, r.LocalHash, aliases); ok {
				if rel.Tag == r.Latest {
					return rel.Tag, true
				}
				matches[rel.Tag] = true
				continue
			}
			if !strings.EqualFold(path.Ext(a.Name), ".zip") && a.Digest != "" {
				continue
			}
			if !deep || a.Size <= 0 || a.Size > 8<<20 || ctx.Err() != nil {
				continue
			}
			data, exists := b.assets[a.URL]
			if !exists {
				if attempts >= 5 || a.Size > b.bytes {
					continue
				}
				attempts++
				b.bytes -= a.Size
				v, e := fetchContext(ctx, a.URL, a.Size)
				if e != nil || int64(len(v)) != a.Size || (a.Digest != "" && !strings.EqualFold(a.Digest, "sha256:"+hash(v))) {
					b.assets[a.URL] = nil
					continue
				}
				data = v
				b.assets[a.URL] = v
			}
			if len(data) > 0 {
				if _, ok := matchAsset(a, data, r.LocalHash, aliases); ok {
					if rel.Tag == r.Latest {
						return rel.Tag, true
					}
					matches[rel.Tag] = true
				}
			}
		}
	}
	if matches[r.Latest] {
		return r.Latest, true
	}
	if len(matches) == 1 {
		for tag := range matches {
			return tag, true
		}
	}
	if len(matches) > 1 {
		return "", true
	}
	return "", false
}
func checkRow(ctx context.Context, root string, r Row, entries []CatalogEntry, cfg Settings, b *checkBudget) Row {
	if r.Source == identityReviewSource {
		return r
	}
	applyKnownFork(root, &r)
	// If no known or PortWatch repository exists, an exact directory
	// filename can identify a project before fuzzy GitHub search.
	if r.Repo == "" && len(catalogCandidates(r.Rel, entries)) == 0 && ctx.Err() == nil {
		candidates := directoryMatches(r, b.directory(ctx))
		if len(candidates) == 1 {
			m := candidates[0]
			if m.Homepage != "" {
				r.Repo = m.Homepage
				r.Source = "aVIary repository suggestion"
			} else if applyDirectory(root, &r, b.directoryEntries, cfg) {
				return r
			}
		}
	}
	findRepo(ctx, &r, entries)
	if r.Source != identitySource {
		b.resolveFork(ctx, root, &r, cfg)
	}
	if r.Repo == "" {
		if r.Status == "Multiple forks / review repo" {
			return r
		}
		if len(r.Candidates) <= 1 && ctx.Err() == nil && applyDirectory(root, &r, b.directory(ctx), cfg) {
			return r
		}
		if len(r.Candidates) > 1 {
			r.Status = "Multiple sources / link repo"
		} else if r.Status == "Pending" {
			r.Status = "Repository not found"
		}
		return r
	}
	r.Link = releaseIndex(r.Repo)
	key := strings.ToLower(r.Repo)
	rs, ok := b.repo[key]
	e := b.errors[key]
	if !ok {
		rs, e = b.fetchReleases(ctx, r.Repo)
		b.repo[key] = rs
		b.errors[key] = e
	}
	if e != nil {
		status, reason := githubFailure(e)
		r.Status = status
		if r.Evidence != "" {
			r.Evidence += " | "
		}
		r.Evidence += reason
		return r
	}
	b.rememberIdentityReleases(r.Repo, rs)
	latest, ok := chooseLatest(rs, cfg.IncludePre)
	if r.Fork && customChannel(r.Installed) != "" {
		var same []Release
		for _, rel := range rs {
			if customChannel(rel.Tag) == customChannel(r.Installed) {
				same = append(same, rel)
			}
		}
		latest, ok = chooseLatest(same, cfg.IncludePre)
	}
	if !ok {
		r.Status = "No published release"
		if !r.Fork && ctx.Err() == nil {
			applyDirectory(root, &r, b.directory(ctx), cfg)
		}
		return r
	}
	r.Latest = latest.Tag
	r.Link = releasePage(r.Repo, latest.Tag)
	if f, e := target(root, r.Rel); e == nil {
		r.LocalHash, _ = fileHash(f)
	}
	if r.Source == identitySource {
		if tag, matched := b.match(ctx, r, rs, false); matched && tag != "" {
			r.Installed = tag
		}
		markStatus(&r, true)
	} else if r.Fork {
		markStatus(&r, true)
	} else if len(r.PackageFiles) > 0 {
		b.matchDiscoveredPackage(ctx, root, &r, rs, cfg.Deep)
	} else if strings.EqualFold(r.Repo, hustleRepo) && isHustleMain(r.Rel) {
		b.matchHustle(ctx, root, &r, rs, cfg.Deep)
	} else if strings.EqualFold(r.Repo, carSwapRepo) && strings.EqualFold(path.Base(r.Rel), "carswap.dll") {
		b.matchCarSwap(ctx, root, &r, rs, cfg.Deep)
	} else {
		// Direct SHA-256 comparison is always attempted. Small ZIPs are bounded.
		tag, matched := b.match(ctx, r, rs, cfg.Deep && (r.Meta == "" || !r.Confirmed))
		partial := rangeMatch{}
		if !matched && cfg.Deep && (r.Meta == "" || !r.Confirmed) {
			partial = b.matchLarge(ctx, r, rs)
			tag, matched = partial.tag, partial.matched
		}
		if matched {
			r.Confirmed = true
			if tag != "" {
				r.Installed = tag
				r.Evidence = "Release binary SHA-256 match"
				if partial.matched {
					r.Evidence = "Large release ZIP: binary SHA-256 match (package not verified)"
				}
			} else {
				if strings.HasPrefix(r.Evidence, bannerEvidence) {
					r.Evidence += " / binary matches multiple older releases"
				} else {
					r.Installed = "Unknown"
					r.Evidence = "Identical binary in multiple releases"
				}
			}
		}
		markStatus(&r, r.Confirmed)
		if partial.matched && tag != "" {
			if tag == r.Latest {
				r.Status = "Binary current / verify package"
			}
			if r.Update && !partial.latestChecked {
				r.Update = false
				r.Status = "Possible update / verify package"
			}
		}
		if r.Update && r.Evidence == "Local file metadata" {
			r.Evidence += " (verify against release notes)"
		}
	}

	return r
}
func cacheKey(root string, r Row) string { return strings.ToLower(root) + "|" + strings.ToLower(r.Rel) }
func (a *App) snapshot() (Settings, []Row, string, bool, ScanProgress) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.cfg
	cfg.Profiles = append([]RunnerProfile(nil), cfg.Profiles...)
	return cfg, append([]Row(nil), a.rows...), a.progress, a.busy, a.scanProgress
}
func (a *App) updateSettings(fn func(*Settings)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy {
		return fail("Wait for the current check or cancel it")
	}
	fn(&a.cfg)
	return save(filepath.Join(data, "checker-settings.json"), a.cfg)
}
func (a *App) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}
func (a *App) start(force bool) error {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return nil
	}
	cfg := a.cfg
	root, e := runnerRoot(cfg.Runner)
	if e != nil {
		a.mu.Unlock()
		return e
	}
	if a.sharedReleases == nil {
		a.sharedReleases = map[string]sharedRelease{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	a.busy = true
	a.cancel = cancel
	a.progress = "Scanning local files…"
	a.scanProgress = ScanProgress{Serial: a.scanProgress.Serial + 1, Total: -1}
	previousRows := map[string]Row{}
	if !strings.EqualFold(a.root, root) {
		a.rows = nil
	} else {
		for _, r := range a.rows {
			previousRows[cacheKey(root, r)] = r
		}
	}
	a.root = root
	a.mu.Unlock()
	go func() {
		defer cancel()
		defer a.recoverScan()
		rows, warn := scan(root, cfg.Mappings)
		seedRows := map[string]Row{}
		for i := range rows {
			r := &rows[i]
			applyKnownFork(root, r)
			key := cacheKey(root, *r)
			keepArtwork(r, previousRows[key])
			if prev, ok := a.cache[key]; ok {
				keepArtwork(r, prev.Row)
			}
			seedRows[key] = *r
		}
		b := &checkBudget{bytes: 48 << 20, assets: map[string][]byte{}, repo: map[string][]Release{}, errors: map[string]error{}, icons: map[string][]byte{}, sharedReleases: a.sharedReleases, forceReleases: force}
		b.loadIdentity()
		// The registry is raw GitHub data, with its existing daily cache.
		b.registry = localModRegistry()
		refreshRegistry := force
		for _, r := range rows {
			if r.Kind != "mod" {
				continue
			}
			prev, ok := a.cache[cacheKey(root, r)]
			if !ok || strings.Split(prev.Row.Fingerprint, "|identity:")[0] != r.Fingerprint || time.Since(prev.Time) >= 24*time.Hour {
				refreshRegistry = true
				break
			}
		}
		if refreshRegistry {
			registryCtx, cancelRegistry := context.WithTimeout(ctx, 4*time.Second)
			b.registry = cachedModRegistry(registryCtx)
			cancelRegistry()
		}
		for i := range rows {
			r := &rows[i]
			if r.Kind != "mod" {
				continue
			}
			prev := a.cache[cacheKey(root, *r)].Row
			c := identityCandidates(r.Rel, b.registry)
			// Preserve discovered alternatives for this filename across restarts.
			if prev.IdentityGroup != "" {
				for _, repo := range append(append([]string(nil), prev.Candidates...), prev.Repo) {
					if validRepo(repo) {
						k := strings.ToLower(repo)
						if _, ok := c[k]; !ok {
							c[k] = modRegistryEntry{Repo: repo, Name: path.Base(repo)}
						}
					}
				}
			}
			if len(c) > 1 || prev.IdentityGroup != "" {
				b.resolveIdentity(ctx, root, r, prev, c)
			}
		}

		a.mu.Lock()
		a.rows = append([]Row(nil), rows...)
		a.progress = "Identifying mod packages…"
		a.mu.Unlock()
		var entries []CatalogEntry
		needsDiscovery := false
		for _, r := range rows {
			if r.Kind != "mod" || r.Confirmed || r.IdentityGroup != "" {
				continue
			}
			prev, ok := a.cache[cacheKey(root, r)]
			if !ok || !safeCacheResult(prev.Row) || prev.Row.Fingerprint != r.Fingerprint || prev.Row.Meta != r.Meta || prev.Pre != cfg.IncludePre || prev.Deep != cfg.Deep || time.Since(prev.Time) >= 30*time.Minute || (r.Repo != "" && !strings.EqualFold(r.Repo, prev.Row.Repo)) {
				needsDiscovery = true
				break
			}
		}
		if needsDiscovery {
			discoveryCtx, cancelDiscovery := context.WithTimeout(ctx, 35*time.Second)
			entries = b.discover(discoveryCtx, root, rows, cfg)
			cancelDiscovery()
		} else {
			d := loadDiscoveryIndex()
			b.discovery = &d
			if cfg.Deep {
				applyDiscoveredPackages(root, rows, d.Packages)
			}
			applyDiscoveryHints(rows, &d)
		}
		loaded := entries != nil

		visible := append([]Row(nil), rows...)
		for i, r := range rows {
			key := cacheKey(root, r)
			// Recheck identity after package/repository discovery.
			if r.Repo != "" && !strings.EqualFold(r.Repo, seedRows[key].Repo) {
				r.Icon = nil
			}
			if r.Source != identityReviewSource {
				keepArtwork(&r, previousRows[key])
				if prev, ok := a.cache[key]; ok {
					keepArtwork(&r, prev.Row)
				}
			}

			rows[i] = r
			visible[i] = r
			if prev, ok := a.cache[cacheKey(root, r)]; ok && priorUpdateApplies(root, r, prev, cfg) {
				visible[i] = previousUpdateRow(prev, "refresh pending")
			}
		}
		a.mu.Lock()
		a.rows = visible
		a.mu.Unlock()
		order := []int{}
		for i, r := range rows {
			if r.Kind == "mod" {
				order = append(order, i)
			}
		}
		sort.SliceStable(order, func(i, j int) bool {
			x, y := rows[order[i]], rows[order[j]]
			a, c := forkEligible(x, cfg.Deep), forkEligible(y, cfg.Deep)
			if a != c {
				return !a
			}
			return x.Confirmed && !y.Confirmed
		})
		a.mu.Lock()
		a.scanProgress.Total = len(order)
		a.mu.Unlock()
		checked := 0
		for _, i := range order {
			if ctx.Err() != nil {
				break
			}
			r := rows[i]
			a.mu.Lock()
			a.scanProgress.Current = r.Name
			a.progress = fmt.Sprintf("Checking %d of %d: %s", checked+1, len(order), r.Name)
			a.mu.Unlock()
			key := cacheKey(root, r)
			prev, ok := a.cache[key]
			age := time.Since(prev.Time)
			ttl := 30 * time.Minute
			if prev.Row.Repo == "" && prev.Row.DirectoryID == "" {
				ttl = 6 * time.Hour
			}
			if !force && ok && hubCacheOK(cfg,r,prev.Row) && r.IdentityGroup == prev.Row.IdentityGroup && (r.IdentityGroup == "" || (r.Source == prev.Row.Source && r.LocalHash == prev.Row.LocalHash && r.IdentityAttempt.Equal(prev.Row.IdentityAttempt))) && (!r.Fork || prev.Row.Fork) && (!forkEligible(r, cfg.Deep) || priorForkApplies(root, r, prev.Row) || priorForkSearchApplies(root, r, prev, cfg, time.Now())) && (!prev.Row.Fork || priorForkApplies(root, r, prev.Row)) && safeCacheResult(prev.Row) && age >= 0 && age < ttl && prev.Row.Kind == r.Kind && prev.Row.Fingerprint == r.Fingerprint && prev.Row.Meta == r.Meta && prev.Pre == cfg.IncludePre && prev.Deep == cfg.Deep && (!r.Confirmed || prev.Row.Confirmed) && (r.Repo == "" || strings.EqualFold(r.Repo, prev.Row.Repo) || (prev.Row.Fork && priorForkApplies(root, r, prev.Row))) && (!prev.Row.Update || priorUpdateApplies(root, r, prev, cfg)) {
				r = prev.Row
				keepArtwork(&r, previousRows[key])
			} else {
				if r.Repo == "" && r.Source != identityReviewSource && !loaded {
					entries = cachedCatalog(ctx)
					loaded = true
				}
				if ok && r.IdentityGroup == "" && priorForkApplies(root, r, prev.Row) {
					if !strings.EqualFold(r.Repo, prev.Row.Repo) {
						r.Icon = nil
						keepArtwork(&r, prev.Row)
					}
					r.Repo, r.Source, r.Name, r.Installed = prev.Row.Repo, forkSource, prev.Row.Name, prev.Row.Installed
					r.Confirmed, r.Fork, r.ForkChecked = true, true, true
					r.LocalHash, r.Evidence = prev.Row.LocalHash, "Fork release binary SHA-256 match"
					keepArtwork(&r, prev.Row)
				}
				if ok && r.IdentityGroup == "" && priorForkSearchApplies(root, r, prev, cfg, time.Now()) {
					r.ForkChecked, r.ForkCheckedAt = true, prev.Row.ForkCheckedAt
				}
				before := r
				r = guardedRow(r, func() Row { return b.checkSources(ctx, root, r, entries, cfg) })
				if ok && r.Hub=="" && r.IdentityGroup == "" {
					b.revalidateReplacement(ctx, root, &r, prev.Row, entries)
					if r.Source == identitySource {
						r = guardedRow(r, func() Row { return b.checkSources(ctx, root, r, entries, cfg) })
					}
				}

				if !strings.EqualFold(before.Repo, r.Repo) && before.Repo != "" && hash(r.Icon) == hash(before.Icon) {
					r.Icon = nil
				}
				if r.Source != identityReviewSource {
					keepArtwork(&r, before)
					keepArtwork(&r, previousRows[key])
				}
				if ok && r.Source != identityReviewSource {
					keepArtwork(&r, prev.Row)
				}
				if ctx.Err() != nil && (r.Status == "Pending" || incompleteUpdateRefresh(r)) {
					r.Status = "Not checked"
				}
				if ok && (!r.Fork || strings.EqualFold(r.Repo, prev.Row.Repo)) && (incompleteUpdateRefresh(r) || uncertainSameRelease(r, prev.Row)) && priorUpdateApplies(root, rows[i], prev, cfg) {
					// Keep the confirmed release notice when refreshing fails.
					// Do not refresh the cache timestamp or persist the stale label.
					reason := "refresh incomplete"
					if githubFailedStatus(r.Status) {
						reason += " | " + r.Evidence
					}
					r = previousUpdateRow(prev, reason)
				} else if ok && githubFailedStatus(r.Status) {
					r = retainVerifiedVersion(root, r, prev, cfg)
				} else if ctx.Err() == nil && !incompleteUpdateRefresh(r) {
					a.cache[key] = CachedResult{Row: r, Time: time.Now(), Pre: cfg.IncludePre, Deep: cfg.Deep}
				}
			}
			// Refresh artwork even when a release check failed or was cached.
			// Known and remembered raw URLs do not consume REST API quota.
			if validRepo(r.Repo) && r.Source != identityReviewSource && ctx.Err() == nil {
				artKey := strings.ToLower(r.Repo)
				icon, found := b.icons[artKey]
				if !found {
					iconctx, cancel := context.WithTimeout(ctx, 8*time.Second)
					_, checkedOnline := b.repo[artKey]
					icon = repositoryArt(iconctx, r.Repo, force, checkedOnline && b.errors[artKey] == nil && !githubFailedStatus(r.Status) && r.Latest != "" && r.Latest != "—")
					cancel()
					b.icons[artKey] = icon
				}
				if validArtwork(icon) {
					r.Icon = icon
					if saved, ok := a.cache[key]; ok && strings.EqualFold(saved.Row.Repo, r.Repo) {
						saved.Row.Icon = icon
						a.cache[key] = saved
					}
				}
			}

			rows[i] = r
			// A canceled in-flight check does not count as completed.
			if ctx.Err() == nil {
				checked++
			}
			a.mu.Lock()
			a.rows[i] = r
			a.scanProgress.Checked = checked
			a.mu.Unlock()
		}
		if len(a.cache) > 750 {
			a.cache = map[string]CachedResult{}
		}
		for k, v := range a.cache {
			if !v.Row.Update && time.Since(v.Time) > 7*24*time.Hour {
				delete(a.cache, k)
			}
		}
		b.persistIdentity()
		if b.discovery != nil {
			b.discovery.persist()
		}
		_ = save(filepath.Join(data, "checker-cache-v2.2.3.json"), a.cache)
		status := fmt.Sprintf("Checked %d of %d mods. No game files changed.", checked, len(order))
		stopped := ctx.Err() != nil
		if stopped {
			status = fmt.Sprintf("Stopped after %d of %d mods. Check again to continue.", checked, len(order))
			a.mu.Lock()
			for i := range a.rows {
				if a.rows[i].Status == "Pending" {
					a.rows[i].Status = "Not checked"
				} else if a.rows[i].Update {
					a.rows[i].Evidence = strings.ReplaceAll(a.rows[i].Evidence, "refresh pending", "refresh incomplete")
				}
			}
			a.mu.Unlock()
		}
		if warn != "" {
			status += " Scan warning: " + warn
		}
		a.mu.Lock()
		a.progress = status
		a.scanProgress.Finished = time.Now()
		a.scanProgress.Stopped = stopped
		a.scanProgress.Current = ""
		a.busy = false
		a.cancel = nil
		a.mu.Unlock()
	}()
	return nil
}
