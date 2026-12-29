<div align="center">

<img src="assets/vital-banner.png" alt="VItal by Proper — Mod Update Checker" width="850">

**Less time checking. More time playing.**

A portable GTA VI mod update and compatibility checker for Windows.

[**Download the latest release →**](https://github.com/properrrr/VItal/releases/latest)

Windows x64 · Portable · No installer required · [15 languages](#supported-languages)

</div>

GTA VI mods can change daily, sometimes hourly. Add your runner folders once and VItal will check the selected installation against [GitHub, GTAHub, Codefloe and GitLab](#update-sources). Click a yellow **UPDATE AVAILABLE** button to open the release page.

**New in [v2.5.1](https://github.com/properrrr/VItal/releases/tag/v2.5.1)** · VItal now supports [15 languages](#supported-languages). Deep scans also recognize more forked releases, even when the version Windows displays differs from the release tag.

## How VItal identifies forks

When an installed file’s SHA-256 matches a verified registry entry for its repository, VItal can use the published release tag. For example, Windows reports the [Proper NoRR fork of Volumetric Drift Smoke](https://github.com/properrrr/gta6-volumetric-drift-smoke) as `2.3.0.1`. VItal recognizes it as `v2.3.0-proper.1` and checks the fork for updates. The [original mod](https://github.com/robin00795/gta6-volumetric-drift-smoke) still checks robin00795’s releases.

## Check mod compatibility

Run **Check for updates**, then select **Compatibility** to see which mods need attention and why. The number on the button counts affected mods. Select **← Back to mods** to return to the installed list.

- **Red warnings** flag potential conflicts and missing dependencies.
- **Orange warnings** flag shared hotkeys, duplicate files, matching filenames in `mods` and `bin/mods`, and native 32-bit modules. VItal also checks standard VODKA locations for missing VISE components.

A mod can be up to date and still have a compatibility warning. Check the listed files and the author's instructions before changing anything. These checks run locally without extra GitHub API requests. They can't confirm how a mod will behave in game.

## Search and share your mod list

Press **Ctrl+F** to search the current view by mod name, filename, repository, version, status or key binding. Try `F8` in **Key bindings** to see which mods use it. Press **Esc** in the search box to clear the search.

| Choose a view | What you'll see |
| --- | --- |
| **Key bindings** | Shortcuts found in supported local configuration files. Hard-coded defaults may be missing. |
| **Disabled mods** | Files in recognized disabled folders or with `.off` or `.disabled` suffixes. |
| **Unverified mods** | Mods whose update status needs a closer look. |

Use **Copy list** or press **Ctrl+C** with the table focused to copy the visible results. Review the relative filenames, versions, shortcuts and warnings before sharing.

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
| Italian | Italiano |
| Dutch | Nederlands |
| Japanese | 日本語 |
| Korean | 한국어 |
| Indonesian | Bahasa Indonesia |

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
3. Click **Add runner…** and choose a suggested runner or browse to your folder. Use **Rename** to change the suggested profile name.
4. Add any other installations and switch between them using the runner dropdown. VItal checks the selected runner automatically.
5. Open **Update sources ▾** beside **Language** to choose which sites to check.
6. Click the green **Check for updates** button to refresh manually. Click a yellow update button to visit the mod's latest release or independent listing.

VItal remembers your profiles and the last selected runner. Existing single-runner settings are migrated automatically. Cancel or finish an active scan before switching.

If you moved or deleted a runner folder, select its saved entry and confirm the name and path before removing it. This removes only the profile from VItal's list.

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

### [v2.5.1 — Expanded Languages & Improved Mod Detection](https://github.com/properrrr/VItal/releases/tag/v2.5.1)

- Added Italian, Dutch, Japanese, Korean and Indonesian. All 15 languages work offline, and upgrading preserves your language choice.
- Fixed deep scans showing **Compare releases** when a verified file matched a release with a different version format.
- Improved detection of the Proper NoRR smoke fork while keeping the original mod’s update source separate.
- Fixed stale version comparisons by refreshing affected cached results on the next scan.

### [v2.5.0 — The Compatibility Update](https://github.com/properrrr/VItal/releases/tag/v2.5.0)

- Added [compatibility checks](#check-mod-compatibility) with color-coded warnings, details for each affected mod and a **Back to mods** button.
- Added [live search and Copy list](#search-and-share-your-mod-list), plus views for key bindings, disabled mods and unverified mods.
- Improved mod identification, runner discovery and translations. You can now remove saved runners even after their folders are gone.

### [v2.4.8 — Expanded Mod Discovery & Update Sources](https://github.com/properrrr/VItal/releases/tag/v2.4.8)

- Added automatic Codefloe and GitLab discovery and an **Update sources** menu beside **Language**.
- Added registry fingerprints to identify installed versions from matching files and supported installer records. New fingerprints can reach users through the daily registry refresh.
- Fixed a cache issue that could leave newly registered mods showing **Repository not found**.
- VItal reuses search results during a scan and pauses requests to a rate-limited optional site for the rest of that scan.

[View all releases and older patch notes →](https://github.com/properrrr/VItal/releases)

## Features

- [Compatibility warnings](#check-mod-compatibility) for conflicts, missing dependencies, duplicate files and shared hotkeys.
- [Search and filters](#search-and-share-your-mod-list) with keyboard shortcuts and a shareable list of results.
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

VItal adapts compatibility checks, runner discovery and file identification data from [Palm](https://github.com/signup098ezxs/Palm) by signup098ezxs. The source ZIP includes Palm's MIT license in `PALM-LICENSE.txt`.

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
