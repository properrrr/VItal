package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// A prior alert is valid only for the same locally scanned mod, repository,
// and release channel. Re-read the binary hash when it was previously known
// (bounded by fileHash) so a same-sized replacement is not mistaken for old.
func priorUpdateApplies(root string, current Row, prev CachedResult, cfg Settings) bool {
	old := prev.Row
 if !hubCacheOK(cfg,current,old){return false}
 if current.Source == identityReviewSource || !old.Update || current.Kind != "mod" || current.Fingerprint == "" ||
		old.Fingerprint != current.Fingerprint || old.Meta != current.Meta || prev.Pre != cfg.IncludePre ||
		prev.Deep != cfg.Deep || !safeCacheResult(old) || (old.Hub=="" && old.Repo == "" && old.DirectoryID == "") ||
		(current.Repo != "" && !strings.EqualFold(current.Repo, old.Repo) && !priorForkApplies(root, current, old)) ||
		(current.Confirmed && !old.Confirmed) {
		return false
	}
	if old.LocalHash != "" {
		f, e := target(root, current.Rel)
		if e != nil {
			return false
		}
		actual, e := fileHash(f)
		if e != nil || actual != old.LocalHash {
			return false
		}
	}
	return true
}

func previousUpdateRow(prev CachedResult, reason string) Row {
	r := prev.Row
	r.Evidence += " | Last verified " + prev.Time.Local().Format("Jan 2, 2006") + "; " + reason
	return r
}

func incompleteUpdateRefresh(r Row) bool {
	return r.Status == "Not checked" || githubFailedStatus(r.Status) ||
		strings.HasSuffix(r.Status, " check failed")
}

func carPackageFingerprint(root string, r Row) string {
	patches, e := installedCarPatches(root, r)
	if e != nil {
		return "|carswap:unverified"
	}
	// JSON sorts map keys, making the signature independent of ledger order.
	sig := make(map[string]string, len(patches))
	for name, p := range patches {
		sig[name] = fmt.Sprintf("%s:%d", p.sha, p.size)
	}
	b, _ := json.Marshal(sig)
	return "|carswap:" + hash(b)
}

// A bounded asset request can fail even when the release feed itself works.
// Preserve a last-verified warning for the same unchanged mod and release;
// do not preserve it over explicit contradictory version evidence.
func uncertainSameRelease(current, old Row) bool {
	if current.Latest != old.Latest || !strings.EqualFold(current.Repo, old.Repo) ||
		current.Evidence == "Identical binary in multiple releases" {
		return false
	}
	switch current.Status {
	case "Version unknown", "Package version unknown", "Possible update / verify package":
		return true
	}
	return false
}

// Cached rows created by an older version must not reintroduce unsupported
// providers or non-GitHub release links through the UI or cached fast path.
func githubCacheResult(row Row) bool {
	if row.Repo != "" && !validRepo(row.Repo) {
		return false
	}
	for _, candidate := range row.Candidates {
		if !validRepo(candidate) {
			return false
		}
	}
	if row.Link != "" {
		if row.Repo == "" || (row.Link != releaseIndex(row.Repo) &&
			row.Link != releasePage(row.Repo, row.Latest)) {
			return false
		}
	}
	return true
}

// Directory links must be generated from a validated slug; no stored or
// registry-provided external links can be opened.
func safeCacheResult(row Row) bool {
 if row.Hub!=""{return row.Kind=="mod" && row.Repo=="" && row.DirectoryID=="" && row.Link!="" && row.Link==hubLink(row.Hub)}
	if row.DirectoryID == "" {
		return githubCacheResult(row)
	}
	if row.Link == "" || row.Link != directoryPage(row.DirectoryID) {
		return false
	}
	if row.Source != directorySource || row.Kind != "mod" {
		return false
	}
	row.Link = ""
	return githubCacheResult(row)
}

// A failed refresh can display last verified versions, but never claim a
// fresh "Up to date" result or carry a version over a replaced file.
func retainVerifiedVersion(root string, r Row, prev CachedResult, cfg Settings) Row {
	old := prev.Row
	if !validRepo(r.Repo) || !strings.EqualFold(r.Repo, old.Repo) || !safeCacheResult(old) || incompleteUpdateRefresh(old) ||
		old.DirectoryID != "" || r.Fingerprint == "" || r.Fingerprint != old.Fingerprint ||
		r.Meta != old.Meta || prev.Pre != cfg.IncludePre || prev.Deep != cfg.Deep {
		return r
	}
	if old.LocalHash != "" {
		p, e := target(root, r.Rel)
		if e != nil {
			return r
		}
		h, e := fileHash(p)
		if e != nil || h != old.LocalHash {
			return r
		}
	}
	if old.Installed != "" && old.Installed != "Unknown" {
		r.Installed = old.Installed
	}
	if old.Latest != "" {
		r.Latest = old.Latest
		r.Link = releasePage(r.Repo, old.Latest)
	}
	r.Evidence += " | Last verified " + prev.Time.Local().Format("Jan 2 3:04 PM")
	return r
}
