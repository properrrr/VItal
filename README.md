<div align="center">

<img src="assets/vital-banner.png" alt="VItal by Proper — Mod Update Checker" width="850">

**Less time checking. More time playing.**

A lightweight, standalone GTA VI mod update checker for Windows.

[**Download the latest release →**](https://github.com/properrrr/VItal/releases/latest)

Windows x64 · Portable · No installer required

</div>

With GTA VI mods being updated daily — sometimes even hourly — keeping track of what you have installed, which versions you're running, and where to find the latest releases can quickly become a headache.

**That's where VItal comes in.**

Add your runner folders once and switch between installations from a single dropdown. VItal discovers the mods in the selected runner, compares their versions against GitHub and community version metadata, and shows you when updates are available.

No more digging through bookmarked repositories or manually checking every mod for updates.

<p align="center">
  <img src="assets/vital-screenshot.webp" alt="VItal by Proper showing installed mods, version comparisons and a yellow Update Available button" width="1000">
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

## New in v2.3.7 — Sortable Columns

- **Clickable column headers** — sort by mod name, installed version, latest version, status or local file.
- **Version-aware sorting** — recognized versions are sorted numerically, including prereleases; unknown versions stay at the bottom when sorting by version.
- **Three-click sorting** — click once for ascending order, again for descending order, and a third time to restore the default ordering. Header arrows indicate the active direction in both light and dark mode.
- **Updates first by default** — available updates remain prioritized when VItal opens. Your selected sort order is retained during refreshes and runner switching.
- Sorting is performed locally and does not add GitHub API requests.

[View the v2.3.7 release →](https://github.com/properrrr/VItal/releases/tag/v2.3.7)

### UI Improvements (v2.3.6)

- **More Mods by Proper ↗** — explore my other GitHub projects directly from VItal using the new button above the light/dark mode toggle.
- **Refined footer layout** — aligned buttons and improved spacing, with a single-line label in both themes.
- Existing runner profiles, mod detection and update checks remain unchanged. The new link does not use GitHub API quota.

[View the v2.3.6 release →](https://github.com/properrrr/VItal/releases/tag/v2.3.6)

### Runner Profiles (v2.3.5)

- **Multiple runner installations** — save, switch between, rename and remove runner profiles from the new dropdown. Removing a profile does not delete runner or mod files.
- **Automatic runner naming** — uses local executable metadata, recognized filenames and folder names, including VODKA and VODKA Continued. No additional GitHub requests are required for naming; ambiguous names can be edited manually.
- **Separate mod lists** — each runner keeps its own installed versions, verified identities and saved repository associations. Switching automatically scans only the selected folder.
- **Shared GitHub caches** — recent release metadata, artwork and discovery information can be reused across profiles, reducing repeat API requests. Manual checks can refresh release metadata.
- **Improved interface** — a brighter green **Check for updates** button in light and dark mode. Yellow update buttons remain unchanged.
- **Automatic profile migration** — your existing runner becomes a saved profile, and VItal remembers your last selection.

[View the v2.3.5 release →](https://github.com/properrrr/VItal/releases/tag/v2.3.5)

### Smarter Mod Detection (v2.3.4)

- **Automatic mod identity detection** — distinguishes different mods that use the same filename by comparing SHA-256 fingerprints against published release assets.
- **Smarter replacement detection** — recognizes when a previously verified mod has been swapped out, and corrects the name, repository, version and artwork when the new identity is verified.
- **Improved detection of mods with identical or similar filenames** — includes support for projects such as Meritline and SumoNoir Achievements that both use `Achievements.dll`.
- **Rate-limit-friendly discovery** — reuses verified fingerprints and cached results, limits additional GitHub lookups and skips extra discovery when API allowance is low.
- **Safer matching** — ambiguous or unverifiable replacements are flagged for review instead of being assigned an incorrect update.

[View the v2.3.4 release →](https://github.com/properrrr/VItal/releases/tag/v2.3.4)

### Recent improvements

- **Artwork refresh (v2.3.3)** — refreshed mod icons are picked up automatically, and existing icons remain visible if a refresh fails. The VItal header branding has also been refined.
- **Dark mode** — switch between light and midnight dark themes; your preference is remembered.
- **Optional GitHub sign-in** — connect your own GitHub account for a higher API request allowance. No account is required to use VItal.
- **Smarter fork detection** — recognizes custom mod builds and checks the original repository first. Verified forks are remembered, and completed searches for unchanged custom builds are cached to reduce API requests.
- **Live mod status** — the header highlights available updates, fully up-to-date results, incomplete checks and GitHub rate limits.
- **Clearer version comparisons** — the simplified `Version matches` status means version numbers agree, even if the exact build channel cannot be verified.
- **More reliable refreshes** — keeps cached mod artwork and previously verified version information when GitHub is unavailable, avoids unnecessary API requests, and improves window resizing.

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

**v2.2.5 was the first source-available, GitHub-only release.** It supersedes earlier builds with multi-provider support. The screenshot above shows an earlier layout; the current release also includes runner profiles, a green check button, dark mode, GitHub sign-in, a More Mods by Proper button and sortable column headers.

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
