package main

import "strings"

// Repositories are GitHub owner/repository identifiers only.
func validRepo(repo string) bool {
	if !repoPattern.MatchString(repo) {
		return false
	}
	for _, p := range strings.Split(repo, "/") {
		if p == "." || p == ".." {
			return false
		}
	}
	return true
}
func repositoryURL(repo string) string {
	if !validRepo(repo) {
		return ""
	}
	return "https://github.com/" + repo
}
func releaseIndex(repo string) string {
	if base := repositoryURL(repo); base != "" {
		return base + "/releases"
	}
	return ""
}
func apiRepo(repo string) string {
	if !validRepo(repo) {
		return ""
	}
	return "https://api.github.com/repos/" + repo
}
