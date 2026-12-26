<div align="center">

<img src="assets/vital-banner.png" alt="VItal by Proper — Mod Update Checker" width="850">

**Less time checking. More time playing.**

A lightweight, standalone GTA VI mod update checker for Windows.

[**Download the latest release →**](https://github.com/properrrr/VItal/releases/latest)

Windows x64 · Portable · No installer required · [10 languages](#supported-languages)

</div>

With GTA VI mods being updated daily — sometimes even hourly — keeping track of what you have installed, which versions you're running, and where to find the latest releases can quickly become a headache.

**That's where VItal comes in.**

Add your runner folders once and switch between installations from a single dropdown. VItal discovers the mods in the selected runner, compares their versions against GitHub and community version metadata, and shows you when updates are available.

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

VItal scans your runner for installed mods, plugins and scripts, identifies their repositories, and compares your installed versions with the latest published releases on GitHub or reported versions from the aVIary registry.

When an update is available, a yellow **UPDATE AVAILABLE** button takes you to the GitHub release page or the independent mod listing. You decide when and how to install the mod.

**GitHub is the primary release source.** PortWatch supplies GitHub repository suggestions. The public aVIary registry supplies metadata-only fallback version checks, without contacting unsupported repository hosts or downloading their mod binaries.

## Getting started

1. Download the latest **VItal EXE** from [Releases](https://github.com/properrrr/VItal/releases/latest).
2. Run the EXE from a folder of your choice. No setup or administrator privileges are required.
3. Click **Add runner…** and choose your runner folder (for example, your VODKA directory). VItal assigns a profile name automatically; use **Rename** to customize it.
4. Add any other installations and switch between them using the runner dropdown. VItal checks the selected runner automatically.
5. Click the green **Check for updates** button to refresh manually. Click a yellow update button to visit the mod's latest release or independent listing.

VItal remembers your profiles and the last selected runner. Existing single-runner settings are migrated automatically. Cancel or finish an active scan before switching.

## Latest Patch Notes

### [v2.4.0 — International Language Support](https://github.com/properrrr/VItal/releases/tag/v2.4.0)

- Added [10 interface languages](#supported-languages) with automatic Windows language detection.
- Switch languages during a scan in either theme without restarting VItal or using extra GitHub requests.

### [v2.3.7 — Sortable Columns](https://github.com/properrrr/VItal/releases/tag/v2.3.7)

- Click a column header once to sort ascending, twice for descending, and a third time to put available updates first again.
- Version columns sort numerically and keep unknown versions at the bottom. Your sort order carries over when you refresh or switch runners.

### [v2.3.6 — UI Improvements](https://github.com/properrrr/VItal/releases/tag/v2.3.6)

- Added **More Mods by Proper ↗** above the theme toggle so you can explore other projects.
- Adjusted footer spacing to keep button labels on one line in both themes.

[View all releases and older patch notes →](https://github.com/properrrr/VItal/releases)

## Features

- Clickable column sorting with updates-first default and version-aware ordering.
- Saved runner profiles with automatic local naming, quick switching and separate installed mod lists.
- Automatic discovery of `.asi`, `.dll`, `.lua` and `.luau` files in `mods`, `plugins` and `scripts`, including supported `bin` layouts.
- GitHub release checks with optional prereleases, project icons and repository matching.
- Automatic fingerprint-based identity revalidation when a mod is replaced, including competing projects that share a filename.
- Installed version detection using file metadata, embedded version banners (including length-prefixed Rust strings), release hashes and supported installer manifests.
- aVIary registry fallback for uniquely matched mod filenames, including Homestead, with directory-reported versions clearly labeled.
- Bounded partial downloads for supported large release archives, instead of downloading entire mod packs to identify versions.
- Clear separation of mods, dependencies and other files, with an **Updates available** filter.
- Persistent yellow update notices and manual repository links when a mod is not recognized.
- Automatic checks for VItal's own updates, with a prompt before downloading and restarting the application; updates replace the versioned EXE and retire verified rollback copies after successful startup.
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
- VItal itself is currently an unsigned portable application. Download it only from this repository and verify the provided SHA-256 checksum if desired.

## Source and verification

The buildable Go source for the current version is provided as a source ZIP with the [latest release](https://github.com/properrrr/VItal/releases/latest), alongside the Windows executable and its SHA-256 checksum. The source archive includes build instructions and automated tests. The older v2.2.10 source remains available in [`src/`](src/). The published source is provided for inspection and reproducibility; no open-source licence has been selected.

**v2.2.5 was the first source-available, GitHub-only release.** It supersedes earlier builds with multi-provider support.

## Missing a mod? Help improve VItal

VItal automatically tries to identify mods, but some projects have unusual filenames or packaging. If a mod isn't showing, points to the wrong repository, or reports an incorrect version:

- **[Submit a missing mod report](https://github.com/properrrr/VItal/issues/new?template=missing-mod.yml)** — include the mod name, official GitHub repository, installed filename(s), runner and VItal version. No coding required.
- For contributors, submit a [pull request](https://github.com/properrrr/VItal/pulls) updating [`mod-registry.json`](mod-registry.json). Use the official GitHub `owner/repository` and literal installed filenames or runner-relative paths. Do not include game files, binaries or personal information.

Starting with **v2.3.0**, VItal uses automatic package discovery and a remotely maintained mod registry as a fallback. Approved registry associations become available to users when their cached registry refreshes, without requiring a new EXE. Version checks still use the mod's published releases and reliable local evidence; registry entries do not set version numbers.

Starting with **v2.3.4**, multiple projects can share a registered filename. VItal uses verified fingerprints to distinguish them rather than assuming they belong to the same repository. For previously verified replacements, bounded GitHub discovery can also find alternatives outside the registry. Not every mod publishes enough evidence for automatic identification; manual review may still be needed. For shared filenames, use v2.3.4 or newer.

**Community contributions are welcome and appreciated!**

## Support

For other bugs and feature requests, [open an issue](https://github.com/properrrr/VItal/issues/new/choose).

---

<div align="center">

**Made by Proper**

[More Mods by Proper ↗](https://github.com/properrrr?tab=repositories)

<sub>Unofficial community utility. Not affiliated with Rockstar Games, Take-Two Interactive, or the developers of third-party mods and runners.</sub>

</div>
