<div align="center">

<img src="assets/vital-banner.png" alt="VItal by Proper — Mod Update Checker" width="850">

**Less time checking. More time playing.**

A lightweight, standalone GTA VI mod update checker for Windows.

[**Download the latest release →**](https://github.com/properrrr/VItal/releases/latest)

Windows x64 · Portable · No installer required · [10 languages](#supported-languages)

</div>

With GTA VI mods being updated daily — sometimes even hourly — keeping track of what you have installed, which versions you're running, and where to find the latest releases can quickly become a headache.

**That's where VItal comes in.**

Add your runner folders once and switch between installations from a single dropdown. VItal finds mods in the selected runner, checks [GitHub, GTAHub, Codefloe and GitLab](#update-sources), and highlights available updates.

No more digging through bookmarked repositories or manually checking every mod for updates.

## Supported Languages

On first launch, VItal uses your Windows display language if supported and defaults to English otherwise. Use the **Language** dropdown in the lower-left corner to switch instantly. VItal remembers your choice.

| Language | In the dropdown |
| --- | --- |
| English | English |
| Polish | Polski |
| Brazilian Portuguese | Português (Brasil) |
| Spanish | Español |
| German | Deutsch |
| French | Français |
| Russian | Русский |
| Simplified Chinese | 简体中文 |
| Vietnamese | Tiếng Việt |
| Turkish | Türkçe |

Translations are built into the app and work offline. Mod names, runner names, filenames, version numbers and repository links stay unchanged. Some technical messages still appear in English.

[Suggest a translation correction or request a language](https://github.com/properrrr/VItal/issues/new)

## Light & Dark Theme Preview

### Light theme

<p align="center">
  <img src="assets/vital-light.webp" alt="VItal v2.3.7 in light mode" width="1000">
</p>

### Dark theme

<p align="center">
  <img src="assets/vital-dark.webp" alt="VItal v2.3.7 in dark mode" width="1000">
</p>

## What is VItal?

VItal compares installed mods, plugins and scripts with published releases. **GitHub is the recommended source.** PortWatch suggests GitHub repositories, and the aVIary registry provides fallback version information for matching files.

When an update is available, click the yellow **UPDATE AVAILABLE** button to open the project's releases or directory listing. You decide when and how to install the mod.

## Getting started

1. Download the latest **VItal EXE** from [Releases](https://github.com/properrrr/VItal/releases/latest).
2. Run the EXE from a folder of your choice. No setup or administrator privileges are required.
3. Click **Add runner…** and choose your runner folder (for example, your VODKA directory). VItal assigns a profile name automatically; use **Rename** to customize it.
4. Add any other installations and switch between them using the runner dropdown. VItal checks the selected runner automatically.
5. Open **Update sources ▾** beside **Language** to choose which sites to check.
6. Click the green **Check for updates** button to refresh manually. Click a yellow update button to visit the mod's latest release or independent listing.

VItal remembers your profiles and the last selected runner. Existing single-runner settings are migrated automatically. Cancel or finish an active scan before switching.

## Finding mods on GitHub

Keep **Match unknown versions (bounded downloads)** enabled to let VItal search GitHub READMEs for unmatched filenames. For example, VItal can find [Volumetric Drift Smoke](https://github.com/robin00795/gta6-volumetric-drift-smoke) by searching for `fumee_drift.asi`. The search sends the filename to GitHub and keeps the folder path and file contents on your PC.

A README match suggests a repository. VItal checks release files separately to verify the installed version. If multiple projects mention the same file, select the mod, paste the correct repository URL and click **Save link**. The link stays local to the selected runner.

## Update sources

Open **Update sources ▾** beside **Language**. All four sources are checked on a fresh install. **GitHub (Recommended)** stays on. You can toggle **GTAHub**, **Codefloe** and **GitLab.com** independently. VItal remembers your choices and refreshes the selected runner after a change. Upgrading preserves your previous GTAHub setting.

- **Automatic matching** — VItal prefers GitHub for automatic searches. For unresolved mods, it checks enabled sites for public projects with matching names. A name alone is a suggestion. If multiple optional sources match, VItal asks you to choose.
- **Save link** — Select the mod, paste the correct repository URL and click **Save link**. Saved links take priority for that runner when the source is enabled. GitLab links can include nested groups.
- **Include prereleases** — Turn this on to compare preview builds alongside stable releases.

Searches can send a mod name derived from its filename to enabled sites. VItal keeps local folder paths and installed files on your PC. Requests to GTAHub, Codefloe and GitLab use public metadata, carry no GitHub credentials and cost no GitHub API quota. VItal's own updates come exclusively from this GitHub repository.

## Latest Patch Notes

### [v2.4.8 — Expanded Mod Discovery & Update Sources](https://github.com/properrrr/VItal/releases/tag/v2.4.8)

- Added automatic Codefloe and GitLab discovery and an **Update sources** menu beside **Language**.
- Added registry fingerprints to identify installed versions from matching files and supported installer records. New fingerprints can reach users through the daily registry refresh.
- Fixed a cache issue that could leave newly registered mods showing **Repository not found**.
- VItal reuses search results during a scan and pauses requests to a rate-limited optional site for the rest of that scan.

### [v2.4.7 — Smarter Automatic Mod Discovery](https://github.com/properrrr/VItal/releases/tag/v2.4.7)

- VItal can now find a mod by its exact filename in a GitHub README, even when the repository has a different name.
- Discovery searches up to two unmatched filenames per scan and caches completed searches for 24 hours. Your saved links still take priority.

### [v2.4.6 — Security & Update Improvements](https://github.com/properrrr/VItal/releases/tag/v2.4.6)

- Starting with v2.4.6, VItal checks the publisher’s signature and the EXE’s SHA-256 checksum before installing future app updates. You still choose when to update.
- Improved memory handling for Windows version information and images, and updated the Go compiler and standard library.

[View all releases and older patch notes →](https://github.com/properrrr/VItal/releases)

## Features

- Clickable column sorting with updates-first default and version-aware ordering.
- Saved runner profiles with automatic local naming, quick switching and separate installed mod lists.
- Automatic discovery of `.asi`, `.dll`, `.lua` and `.luau` files in `mods`, `plugins` and `scripts`, including supported `bin` layouts.
- [Automatic GitHub discovery](#finding-mods-on-github) using filenames, README mentions and release files.
- GitHub release checks with optional prereleases, project icons and repository matching.
- [Update sources](#update-sources) with independent controls for GTAHub, Codefloe and GitLab and per-runner repository links.
- Automatic fingerprint-based identity revalidation when a mod is replaced, including competing projects that share a filename.
- VItal identifies installed versions using registry fingerprints, file metadata, release hashes, supported installer manifests and embedded version banners. It reads banners in small chunks so it can detect versions in larger mods such as Homestead.
- aVIary registry fallback for uniquely matched mod filenames, including Homestead, with directory-reported versions clearly labeled.
- VItal recognizes Windows-style paths in ZIP files and can check supported large archives by downloading only the parts it needs.
- Separate views for installed mods, dependencies and other files, with an **Updates available** filter.
- VItal matches companion scripts to their plugins using local templates and cached release data. These checks make no extra GitHub API requests.
- Persistent yellow update notices and manual repository links when a mod is not recognized.
- VItal checks for app updates automatically and asks before downloading and restarting. It blocks updates with invalid signatures, mismatched checksums or older version numbers.
- Midnight navy progress bars for mod scans (current mod, completed count and percentage) and VItal's own update checks and downloads.

## Optional GitHub authentication

VItal works without a GitHub account. If you check for updates frequently and encounter GitHub's API limits, click **Connect GitHub** below the repository controls. Enter the displayed device code on GitHub's official website and authorize VItal.

- VItal requests no private-repository permissions.
- Your GitHub password is never entered into VItal.
- Access and refresh tokens are stored using Windows Credential Manager.
- The app displays the remaining API request allowance when GitHub provides it.
- You can disconnect at any time. GitHub's limits still apply; if a limit is reached, the app shows the reason and retry time when available.

## Good to know

- **VItal is a checker, not a mod installer.** It never installs, updates, removes or executes your game mods. Follow each mod author's instructions.
- Version detection is best-effort. An unknown version, ambiguous repository or custom build is not treated as a confirmed update. Directory-reported versions can lag official releases; enable **Include prereleases** for release candidates. You can select a mod, enter its correct repository URL and click **Save link**.
- VItal uses public release and catalog data. It may query unmatched filenames to discover repositories and read bounded release assets for version matching; installed files are not uploaded. Settings and cache live in your Windows AppData folder.
- VItal’s publisher signature applies to in-app updates. The Windows EXE has no Authenticode signature. Download VItal only from [this repository’s releases](https://github.com/properrrr/VItal/releases/latest). If Windows Defender flags a file, leave it blocked and [report the detection name and VItal version](https://github.com/properrrr/VItal/issues/new).

## Source and verification

The buildable Go source for the current version is provided as a source ZIP with the [latest release](https://github.com/properrrr/VItal/releases/latest), alongside the Windows executable and its SHA-256 checksum. The source archive includes build instructions and automated tests. The older v2.2.10 source remains available in [`src/`](src/). The published source is provided for inspection and reproducibility; no open-source licence has been selected.

## Missing a mod? Help improve VItal

VItal automatically tries to identify mods, but some projects have unusual filenames or packaging. If a mod isn't showing, points to the wrong repository, or reports an incorrect version:

- **[Submit a missing mod report](https://github.com/properrrr/VItal/issues/new?template=missing-mod.yml)** — include the mod name, official repository URL, installed filename(s), runner and VItal version. No coding required.
- For contributors, submit a [pull request](https://github.com/properrrr/VItal/pulls) updating [`mod-registry.json`](mod-registry.json). Use literal installed filenames or runner-relative paths. Specify the project as `owner/repository` for GitHub, `codefloe:owner/repository` for Codefloe or `gitlab:group/project` for GitLab. Do not include game files, binaries or personal information.

VItal refreshes its mod registry daily. Approved entries can add repository matches and identify installed versions without a new EXE. VItal compares SHA-256 fingerprints locally against known releases. The release host supplies the latest version. **Save link** only updates your local runner profile.

Multiple projects can share a registered filename. VItal uses verified fingerprints to distinguish them rather than assuming they belong to the same repository. For previously verified replacements, bounded GitHub discovery can also find alternatives outside the registry. Not every mod publishes enough evidence for automatic identification; manual review may still be needed.

**Community contributions are welcome and appreciated!**

## Support

For other bugs and feature requests, [open an issue](https://github.com/properrrr/VItal/issues/new/choose).

---

<div align="center">

**Made by Proper**

[More Mods by Proper ↗](https://github.com/properrrr?tab=repositories)

<sub>Unofficial community utility. Not affiliated with Rockstar Games, Take-Two Interactive, or the developers of third-party mods and runners.</sub>

</div>
