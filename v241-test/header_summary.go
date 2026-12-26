package main

import (
	"fmt"
	"strings"
)

type summaryTone uint8

const (
	summaryNeutral summaryTone = iota
	summaryGood
	summaryUpdate
	summaryCaution
)

type modSummary struct {
	Title, Detail string
	Tone          summaryTone
}

const rateLimitDetail = "Select a mod for retry time. GitHub temporarily limited update checks. Connect GitHub below for more checks."

func modCount(n int) string {
	if n == 1 {
		return "1 mod"
	}
	return fmt.Sprintf("%d mods", n)
}

// All rows, not just the current filter, contribute to the header.
// Only explicitly resolved no-update statuses qualify as verified.
func summarizeMods(rows []Row, busy bool, scan ScanProgress, progress string) modSummary {
	hubError:=false;mods, updates, unverified, failed, limited := 0, 0, 0, 0, 0
	for _, row := range rows {
		if row.Kind != "mod" {
			continue
		}
		mods++
		if row.Status == "GitHub rate limited" || strings.Contains(row.Evidence, "GitHub API rate limit") {
			limited++
		}
		if row.Status==hubFailed {failed++;hubError=true}
 if githubFailedStatus(row.Status) || strings.Contains(row.Evidence, "refresh incomplete |") {
			failed++
		}
		if row.Update {
			updates++
			continue
		}
		switch row.Status {
		case "Up to date", "Preview ahead of stable", "Newer than listed release":
		default:
			unverified++
		}
	}
	if busy {
		detail := "Scanning installed mods…"
		if scan.Total >= 0 {
			detail = fmt.Sprintf("%d of %d mods checked", scan.Checked, scan.Total)
		}
		return modSummary{"CHECKING FOR UPDATES", detail, summaryNeutral}
	}
	if scan.Serial == 0 {
		return modSummary{"READY TO CHECK", "Check your installed mods", summaryNeutral}
	}
	incomplete := scan.Stopped || strings.Contains(progress, "Scan warning:")
	if updates > 0 {
		title := fmt.Sprintf("%d MOD UPDATES AVAILABLE", updates)
		if updates == 1 {
			title = "1 MOD UPDATE AVAILABLE"
		}
		detail := "See highlighted mods below"
		if limited > 0 {
			return modSummary{title, rateLimitDetail, summaryUpdate}
		}
		if incomplete || failed > 0 {
			detail = "Partial results · check again"
		} else if unverified > 0 {
			detail = fmt.Sprintf("%s unverified · see below", modCount(unverified))
		}
		return modSummary{title, detail, summaryUpdate}
	}
	if incomplete {
		return modSummary{"CHECK INCOMPLETE", "Check again to continue", summaryCaution}
	}
	if limited > 0 {
		return modSummary{"GITHUB RATE LIMITED", rateLimitDetail, summaryCaution}
	}
	if hubError {return modSummary{"CHECK INCOMPLETE",hubFailed,summaryCaution}};if failed > 0 {
		return modSummary{"CHECK INCOMPLETE", modCount(failed) + " GitHub checks failed · see below", summaryCaution}
	}
	if mods == 0 {
		return modSummary{"NO MODS FOUND", "Check your runner folder", summaryNeutral}
	}
	if unverified > 0 {
		return modSummary{"NO UPDATES DETECTED", modCount(unverified) + " unverified · see below", summaryCaution}
	}
	return modSummary{"ALL MODS UP TO DATE", "No updates detected", summaryGood}
}
