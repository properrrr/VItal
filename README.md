<div align="center">

<img src="assets/vital-banner.png" alt="VItal by Proper — Mod Update Checker" width="850">

**Less time checking. More time playing.**

A portable GTA VI mod update and compatibility checker for Windows.

[**Download the latest release →**](https://github.com/properrrr/VItal/releases/latest)

Windows x64 · Portable · No installer required · [15 languages](#supported-languages)

</div>

GTA VI mods can change daily, sometimes hourly. Add your runner folders once and VItal will check the selected installation against [GitHub, GTAHub, Codefloe and GitLab](#update-sources). Click a yellow **UPDATE AVAILABLE** button to open the release page.

**New in [v2.5.4](https://github.com/properrrr/VItal/releases/tag/v2.5.4)** · The community registry now covers 224 more projects. [Refresh the registry](#refresh-the-mod-registry) to pick up new matches immediately. [Larger scans](#scanning-large-mod-folders) also keep image-heavy mods from crowding out other files.

## How VItal identifies forks

A fork can share the same filename as the original mod. VItal compares the installed file’s digital fingerprint (SHA-256) with known releases. When it finds a unique match, it can identify which version you have and check the right repository for updates.

## Check mod compatibility

Run **Check for updates**, then select **Compatibility** to see which mods need attention and why. The number on the button counts affected mods. Select the red **← Back to mods** button to return to the installed list.

- **Red warnings** flag potential conflicts and missing dependencies.
- **Orange warnings** flag shared hotkeys, duplicate files, matching filenames in `mods` and `bin/mods`, and native 32-bit modules. VItal also checks standard runner folders for missing components on supported installations.

A mod can be up to date and still have a compatibility warning. Check the listed files and the author's instructions before changing anything. These checks run locally without extra GitHub API requests. They can't confirm how a mod will behave in game.

## Right-click shortcuts

Right-click anywhere on a mod’s row, or select it and press **Shift+F10**. The menu uses the selected runner and works even when you’ve sorted or filtered the list.

| Shortcut | What it does |
| --- | --- |
| **Open file location** | Opens Windows File Explorer with the exact file selected. |
| **Copy file path** | Copies the full path. Check for personal folder names before sharing it. |
| **Open release page** | Opens the release page. For directory matches, choose **Open listing** instead. |
| **Open repository** | Opens the project’s home page on its hosting site. |
| **Find links** | Shows [suggested repositories and search options](#find-links-for-unrecognized-mods) for the selected file. |

VItal dims unavailable actions. If you moved or deleted a file, click **Check for updates** to refresh the list.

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

## Scanning large mod folders

VItal reads folders in batches and can scan up to **2 million directory entries**. Only mod files count toward the separate **10,000-file limit**. That means a mod with thousands of images or textures can still leave room for your other plugins and scripts.

A purple spinner appears while VItal checks your mods. A green checkmark means every checked mod is verified and up to date with no compatibility warnings. If the scan reaches a limit, select **View details** at the bottom of the window to see what stopped it.

VItal groups Vice Living’s phone script and link plugin under **Dependencies** when it finds the main mod in `mods` or `plugins`. Keep those companion files installed. VItal checks Vice Living for updates as a single mod.

## Find links for unrecognized mods

VItal scans the main runner folder and `bin` as well as the usual mod folders. If a DLL beside your runner EXE is missing from **Installed mods**, look under **Other files**. Check **Local file** to distinguish copies in different folders.

1. Select the file and click **Find links**. VItal compares its name against a built-in index of 935 project links without using GitHub API requests.
2. Choose a suggestion to open the project in your browser and fill in the repository URL. If nothing fits, use the menu to search an enabled site or paste the URL yourself.
3. Check the author and filename, then click **Save link** to remember your choice for this runner. A suggested link alone doesn’t verify the installed version.

### Finding mods on GitHub

Keep **Match unknown versions (bounded downloads)** enabled so VItal can search GitHub READMEs for filenames it hasn’t matched. This helps when a mod’s filename differs from its repository name. Only the filename is sent to GitHub for this search. Your folder path and file contents stay on your PC.

VItal checks release files separately to verify the installed version. A README mention alone is only a clue.

## Update sources

Open **Update sources ▾** beside **Language**. All five options are enabled on a fresh install. **GitHub (Recommended)** stays on. You can toggle **GTAHub**, **Codefloe**, **GitLab.com** and **FasterMP** independently. VItal remembers your choices and refreshes the selected runner after a change.

- **Automatic matching** — VItal prefers GitHub for automatic searches. For unresolved mods, it checks enabled sites for public projects with matching names. A name alone is a suggestion. If multiple optional sources match, VItal asks you to choose.
- **Save link** — Select the mod, paste the correct repository URL and click **Save link**. Saved links take priority for that runner when the source is enabled. GitLab links can include nested groups.
- **Include prereleases** — Turn this on to compare preview builds alongside stable releases.

Searches can send a mod name derived from its filename to enabled sites. VItal keeps local folder paths and installed files on your PC. Requests to GTAHub, Codefloe and GitLab use public metadata, carry no GitHub credentials and cost no GitHub API quota. VItal's own updates come exclusively from this GitHub repository.

### Refresh the mod registry

If a mod was recently added to the [community registry](mod-registry.json) or its installed version still shows **Unknown**, choose **Update sources ▾ → Refresh mod registry**. VItal downloads the latest file mappings and version fingerprints, then automatically rechecks the selected runner. The menu shows the last successful refresh time and the number of registered projects.

VItal normally refreshes the registry on the first scan after 24 hours. It also checks for a fresh copy when an app update changes the bundled registry. If a manual refresh fails, VItal keeps the previous copy. Your saved links and source settings stay intact.

### FasterMP

VItal checks [FasterMP](https://fastermp.app/download) when `sixm.dll` and `sixm_host.dll` are together in the runner folder, `bin`, `mods` or `bin/mods`. VODKA Continued downloads FasterMP separately, so your runner and multiplayer client can have different update schedules.

VItal checks both files against signed release records. If the pair doesn’t match a known build, **Installed** stays **Unknown** even when **Latest** shows a build number. The [collection workflow](https://github.com/properrrr/VItal/actions/workflows/fastermp.yml) is scheduled hourly to add new builds to the [FasterMP registry](fastermp-registry.json). VItal verifies the publisher’s signatures locally.

## Latest Patch Notes

### [v2.5.4 — Expanded Mod Support & Smarter Scanning](https://github.com/properrrr/VItal/releases/tag/v2.5.4)

- Added 224 projects to the community registry and improved installed version detection.
- Added [Refresh mod registry](#refresh-the-mod-registry) to **Update sources**, with an automatic recheck after a successful refresh.
- Expanded scans to 2 million directory entries and excluded images and textures from the 10,000 mod-file limit.
- Grouped Vice Living’s required companion files to avoid misleading duplicate warnings.
- Added a purple spinner, a green checkmark for fully verified scans, a red **← Back to mods** button and **View details** for scan warnings. Updated translations across all 15 languages.

### [v2.5.3 — Quick Access Update](https://github.com/properrrr/VItal/releases/tag/v2.5.3)

- Added a [right-click menu](#right-click-shortcuts) to locate a file, copy its path, open the release or repository, and find project links.
- Added **Shift+F10** keyboard access and translated the menu into all 15 supported languages.
- Added checks for moved or missing files. Opening the menu uses no GitHub API requests.

### [v2.5.2 — Expanded Mod Discovery & FasterMP Support](https://github.com/properrrr/VItal/releases/tag/v2.5.2)

- Added **Find links** with 935 indexed projects and search options for GitHub, GTAHub, Codefloe and GitLab.
- Expanded scanning to files beside the runner EXE and directly inside `bin`.
- Added FasterMP update checks and signed build history for identifying older installations.
- Improved recognition of DriveHUD, NativeQuit, Fluid Smoke Dynamics and custom builds. Fixed missed matches in larger aVIary directories and updated PortWatch link detection.

[View all releases and older patch notes →](https://github.com/properrrr/VItal/releases)

## Features

- [Manual registry refresh](#refresh-the-mod-registry) for new repository matches and version fingerprints between automatic checks.
- [Large folder scans](#scanning-large-mod-folders) with separate limits for mod files and directory entries.

- [Right-click shortcuts](#right-click-shortcuts) for local files, release pages and repositories.
- [Compatibility warnings](#check-mod-compatibility) for conflicts, missing dependencies, duplicate files and shared hotkeys.
- [Search and filters](#search-and-share-your-mod-list) with keyboard shortcuts and a shareable list of results.
- Clickable column sorting with updates-first default and version-aware ordering.
- Saved runner profiles with automatic local naming, quick switching and separate installed mod lists.
- Automatic discovery of `.asi`, `.dll`, `.lua` and `.luau` files in `mods`, `plugins` and `scripts`, plus supported files in the runner root and `bin`.
- [Find links](#find-links-for-unrecognized-mods) for unfamiliar mods and [FasterMP checks](#fastermp) for multiplayer installations.
- [Automatic GitHub discovery](#finding-mods-on-github) using filenames, README mentions and release files.
- GitHub release checks with optional prereleases, project icons and repository matching.
- [Update sources](#update-sources) with independent controls for GTAHub, Codefloe, GitLab and FasterMP, plus per-runner repository links.
- Automatic fingerprint-based identity revalidation when a mod is replaced, including competing projects that share a filename.
- VItal identifies installed versions using registry fingerprints, file metadata, release hashes, supported installer manifests and embedded version banners. It reads large files in small chunks to find version banners.
- When a filename uniquely matches an entry in the aVIary registry, VItal can use the version listed there and labels it as directory-reported.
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

After a project is approved, use [Refresh mod registry](#refresh-the-mod-registry) to get the latest entries immediately. Approved entries can add repository matches and identify installed versions without a new EXE. VItal compares SHA-256 fingerprints locally against known releases. The release host supplies the latest version. **Save link** only updates your local runner profile.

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
