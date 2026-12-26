# VItal by Proper v2.4.2 — Mod Update Checker

A portable, standalone native Windows x64 mod update checker for GTA VI runner installations. No mod installation, mod auto-update or mod removal engine. **VItal never changes game or mod files.** VItal itself can be updated with permission. It runs as the current user, not as administrator.

## v2.4.2 — Installed version detection

VItal now scans eligible DLL and ASI data sections in overlapping chunks. This fixes missing version banners in large sections such as Homestead 0.4.1. Files over 64 MiB and ambiguous banners still return Unknown. No extra network requests are required.

## v2.4.1 — Optional GTAHub checks

Enable **Check GTAHub** beside the language selector to allow public metadata requests. VItal can use a matched directory homepage or search by mod name. Review a suggested repository and use **Save link** to confirm it for that runner. Enable **Include prereleases** to compare GTAHub prereleases. GTAHub checks skip drafts and retrieve no mod binaries.

## v2.4.0 — International language support

Choose a language in the lower-left dropdown. The Windows display language is used on first launch when supported; otherwise English is used. Changes apply immediately and are saved in your settings. Includes English, Polish, Brazilian Portuguese, Spanish, German, French, Russian, Simplified Chinese, Vietnamese, and Turkish. The embedded `locales.tsv` catalog is editable by contributors; unknown diagnostics fall back to English. Localization does not alter mod identities, versions, filenames, repository URLs, cached data, or update decisions.

## v2.3.7 — Sortable mod list

- Click Mod / script, Installed, Latest, Status or Local file to sort the visible list; click again to reverse the order, and a third time to return to the original updates-first layout. The active header shows an up/down arrow in light and dark mode.
- Installed and latest versions are sorted numerically where recognized, with unknown versions last. Custom tags are ordered for display only, not used to infer whether an update exists.
- Default startup ordering still puts available updates first. Sorting remains active while rows refresh or runner profiles change; it does not change scanning or network requests. The selected row stays associated with its local file.

## v2.3.6 — More Mods by Proper

- Adds a neutral **More Mods by Proper ↗** button directly above the light/dark mode toggle. Opens Proper's GitHub repositories in your default browser, only when clicked.
- Both footer buttons share a wider, single-line layout in light and dark mode. No new API requests, scan changes or mod installation functionality.

## v2.3.5 — Runner profiles

- Add, switch between, rename and remove locally saved runner profiles. The selector displays the profile name and full folder path. The previous selected runner is migrated automatically.
- Runner names are inferred locally from recognizable EXE filenames, Windows executable version-resource product names, and folder names (including VODKA Continued); editable if information is ambiguous. No runner is executed and no additional GitHub requests are needed for naming.
- Switching rescans only the selected runner; local mod results, installed fingerprints and manual links stay scoped to each folder. Shared public release metadata is reused for five minutes during automatic checks; manual checks bypass it. Artwork, package and registry caches stay shared.
- Profile controls are disabled while a scan runs; cancel or wait before switching. Removing a profile only removes it from the selector, not its installed files or cached associations. A brighter green Check for updates button is available in light and dark mode.

## v2.3.4 — Mod identity revalidation

- Automatically distinguishes competing mods with the same installed filename using SHA-256 fingerprints; includes published direct-DLL digests for Meritline and SumoNoir Achievements.
- Revalidates changed files when multiple repositories share a registered filename; does not assume that a replaced DLL belongs to the previous project. Exact matches update the repository, name, installed version, and icon. Ambiguous or unmatched replacements show a review status.
- Reuses local verified digests, candidate release responses already fetched in the scan, and the cached registry. For changed previously fingerprinted files that no longer match their old release, a bounded repository search and cached package/README hints can suggest alternatives. Only matching published direct asset checksums establish an automatic change.
- New identity discovery is limited to one repository search and two additional release-list lookups per scan. No binary downloads for identity discovery; existing download limits for normal version checks remain. Unresolved identical fingerprints retry after 30 minutes. Optional extra checks are skipped when the reported API allowance is low.
- Unknown builds, repositories that do not publish direct binary digests, and unlisted filename collisions may still need manual repository review.

## v2.3.3 — Artwork refresh and branding polish

- Aligns the “by Proper” byline with the VItal wordmark baseline.
- Uses the new dedicated square VIbrant and VanIty icons from their repositories.
- Rechecks remembered artwork URLs on manual scans (five-minute cooldown) and after seven days on automatic scans, independently of release checks. Old artwork remains visible when a fetch fails.
- Refreshes known artwork directly from raw GitHub URLs, avoiding extra REST API quota usage. Legacy artwork without a remembered URL follows its original cache expiry.

## v2.3.2 — Optional GitHub sign-in, automatic fork detection and dark mode

- Optional Connect GitHub button uses the official GitHub device authorization flow with no requested private repository scopes and no embedded client secret. Access and rotating refresh tokens are stored in Windows Credential Manager, not settings or logs. VItal sends the access token only to api.github.com over HTTPS and never forwards it to download hosts. Disconnect removes the local credential; users may revoke VItal’s authorization in GitHub settings.
- Shows an explanation of API limits and the remaining authenticated core quota when GitHub returns quota headers. Signing in uses the authenticated primary quota, while secondary rate limits are respected for both anonymous and authenticated requests.
- Distinguishes GitHub rate limits, timeouts and HTTP failures; respects server retry/reset times within a running app. Failed checks show their reason and retain last verified versions for unchanged files.
- Avoids repeated package discovery and fork searches for recently checked unchanged mods. Repaints repository controls when the window is resized or the progress layout changes.

- Switch between light and midnight dark mode using the appearance button below Open release. Your preference is saved between launches; yellow update buttons remain unchanged. Native Windows dialogs and some controls may retain the OS theme.

- Keeps existing mod artwork visible during rescans and when GitHub is unavailable. The theme switch is below Open release.
- Matches large fork ZIPs using bounded HTTP Range reads; known Proper.4 binary SHA-256 can identify its fork without searching GitHub, but latest-release checks still require GitHub.
- Searches GitHub forks only for custom version suffixes. Ordinary versions, stable releases, alpha/beta/RC builds and unknown versions use normal repository discovery. Checks upstream first, skips broad searches when upstream is known, and caches completed fork lookups for unchanged files for 24 hours. A matching published release binary SHA-256 is required before switching to a fork. Shared or ambiguous matches are not automatically selected; manual repository links always take priority.
- Bounded to two fork searches, four candidates per search, and 12 MiB of additional asset downloads within the existing scan budget. Large, unpublished or renamed builds may still require a manual link.
- Verified forks are labeled (Fork) and tracked against their own release history.

## v2.3.1 — Live mod status and startup stability

- A live, color-coded mod status in the center of the header shows scan progress, available updates, verified current mods, and unverified or incomplete checks. It is independent of the VItal application update checker.
- Hardened native Windows list rendering and file inspection during scans.
- Isolates failed mod checks and records crash diagnostics in the application data directory.
- Handles files that have been added, removed or changed between scans.

## v2.3.0 — Automatic package discovery

- When a mod is unresolved, VItal prioritizes GitHub repositories using explicit local links, PortWatch, aVIary filename metadata, GitHub repository search and the optional VItal registry.
- Inspects small published release ZIPs and direct file digests, without installing or executing anything. Reads literal filenames from GitHub READMEs as suggestions, never as proof of version or authorship.
- Learns file paths and hashes in a reusable local package index. Exact, non-conflicting package matches group supporting scripts and DLLs under Dependencies. Complete package matches distinguish releases sharing an unchanged loader. Partial or modified packages are not assigned a guessed package version.
- Discovery is deliberately bounded: up to six repositories per scan, up to two eligible assets per repository (8 MiB each), 16 MiB discovery budget within the existing 48 MiB scan budget, 35 seconds for discovery within the existing two-minute scan, and a daily rotating cache. Large packages and unrelated filenames may still need a manual link or later scans. The existing large-ZIP and special mod recipes remain available.
- The optional `mod-registry.json` at the root of properrrr/VItal's main branch can be updated without rebuilding the EXE. It contains literal GitHub repository names and installed filenames/paths only; claims are suggestions until verified. Publish the included file to activate remote registry updates. A built-in fallback works if the remote registry is missing. No arbitrary URLs, commands or install instructions are accepted.
- Disable Match unknown versions to avoid downloading mod release archives. The usual version metadata and existing cached filename suggestions remain available.

## v2.2.12

VICEHUSTLING is grouped as a single checked script package, with its known helper files under Dependencies. Script and helper hashes distinguish releases sharing an identical native helper. Unknown or modified packages are not assigned a guessed version.

## v2.2.11

VISE now appears in the checked mod list as a framework, identified by vise_core.dll. Reads the official adjacent vise-bundle.json version manifest, with Windows file metadata and release hash matching as fallbacks. Its support plugins remain separate dependencies.

## v2.2.10

Recognizes version banners in length-prefixed Rust format strings (including Homestead), with identity and startup-context checks.

## v2.2.9

Adds aVIary registry fallback for uniquely matched mod filenames, including Homestead. GitHub releases remain preferred. Directory version claims are labeled; prerelease filtering is respected. No mod binaries are retrieved, and directory installation rules are never executed.

## v2.2.8

Safely removes verified updater-created rollback EXEs after the replacement opens its window. Unrelated files and unverified backups are left alone.

## v2.2.7

A small animated midnight navy activity bar beneath the VItal update button appears during automatic and manual application checks, and during approved application downloads and verification. It disappears when the operation finishes.

## v2.2.6

A slim midnight navy progress bar displays the current mod, checked count and percentage during manual and startup scans. Discovery uses a moving indicator before the total is known. Completed checks briefly turn green; canceled checks retain their partial progress. The bar hides after three seconds.

## Usage

1. Close any previous VItal version. Run the EXE.
2. Click Add runner and select your runner folder (VODKA, LarpCity/MiniXS or another directory containing mods/plugins/scripts). You can select its mods/plugins/scripts directory instead; VItal locates its parent.
3. Check for updates. VItal scans root-level and bin-level mods, plugins and scripts for ASI, DLL, Lua and Luau files. Click a yellow **UPDATE AVAILABLE** button to open the specific GitHub release or independent directory listing, or select the row and click **Open release**. The actual installation is entirely manual.
4. Yellow update buttons remain visible after opening releases or declining the app update prompt. Confirmed mod alerts are remembered for unchanged local files and labeled with the last verification date while refreshing or if a network check fails. A changed mod, different repository or release channel is checked again. The app update announcement is cached as a tag only; installation always requires verified fresh release metadata. The header byline uses the supplied Bender Regular font rendered into a small high-resolution asset.
5. Filter the list using Installed mods, Updates available, Dependencies, or Other files. VISE support plugins, ViceHook, XInput, runtime components and disabled/helper files do not trigger individual searches. Unclassified nested DLLs or supporting scripts can be manually linked if appropriate.
6. For an ambiguous or unrecognized mod, paste the correct GitHub owner/repository or GitHub URL in the Repository URL field and press Save link. The checker retains that association for the selected runner.

## VItal application updates (separate from mod checks)

- The application checks its own public GitHub release feed every time it starts, independently of its mod scan. The header includes a manual **Check VItal updates** button. Only stable, numerically newer releases are considered.
- The official publisher is `properrrr/VItal`. A missing or unavailable release feed does not prevent normal mod checking.
- Publish a public GitHub release with tag `v2.4.2` and link the versioned executable asset `VItal-v2.4.2.exe` (repeat the convention for every next release). The GitHub-provided SHA-256 asset digest is used when available. Attach the matching `VItal-v2.4.2.exe.sha256` file as a fallback. A bare hexadecimal SHA-256 digest or a standard sha256sum line for that EXE is accepted.
- When a verified newer release is found, VItal asks permission. If accepted, it downloads the versioned EXE into memory (up to 64 MiB), verifies its size and SHA-256 and checks that it is a Windows x64 GUI executable. It then stages the file next to the running application, starts a copy of the current executable as an update helper, closes VItal, replaces it, and relaunches the new version under its latest versioned filename (custom names are retained). It does not run an installer or require elevation. The previous EXE is temporarily preserved next to it with a unique .previous-...exe filename, then removed after successful GUI startup if its hash matches the updater helper. Matching backups from prior updates can also be cleaned up while their helper still exists; unverified backups are left alone. If replacement or immediate process launch fails, the helper attempts to restore the original. If the app folder is not writable, auto-update fails safely; use a writable folder or download manually.
- Only the fixed publisher's HTTPS GitHub release assets are eligible for automatic application updates. The app updater never treats a mod repository as a trusted VItal update source. A release without a valid asset/checksum offers its official release page instead. Checksums protect download integrity but are not an independent publisher signature; the program is unsigned.
- The update replaces the old executable with the latest versioned filename when the original uses the official VItal-vX.Y.Z.exe naming convention. Existing shortcuts pointing at an older filename may need updating. Custom filenames stay unchanged. A conflicting destination is never overwritten. Runner settings and cached mod mappings are kept in AppData. There is no automatic modification of game files.
- The update flow and rollback logic have automated tests. The Windows updater helper, UI and first actual published end-to-end update still need Windows testing before broad distribution.

## Repository policy

GitHub is the default provider. PortWatch supplies GitHub suggestions and aVIary supplies directory metadata. Enabling GTAHub allows requests to git.gtahub.st for matching projects and release versions, including configured repository links. The separate client sends no GitHub credentials. Application updates still come exclusively from the publisher's GitHub releases.

## Version and source evidence

- If a native ASI/DLL lacks a Windows version resource, VItal reads bounded PE data sections without loading or executing the plugin. It recognizes a product-specific banner or directly adjacent NUL-terminated mod-name/version strings (ASCII or UTF-16LE); conflicting candidates are left unknown. VIbrant's banner is supported specifically, including the RP build suffix (the "-vise" integration suffix is not a version). VI-Stance's adjacent name/version constants are also supported. Arbitrary dependency version numbers are not treated as mod versions. Private/custom builds are identified without presenting an upstream release as a safe downgrade.
- Project logos are selected from their own README and repository artwork, not the developer's profile avatar. VIbrant and VanIty use dedicated square project icons; a bundled VanIty fallback is available offline. 64px cached thumbnails are anti-aliased to 40px display size. The application wordmark is also anti-aliased with more header spacing.

- Exact known filenames (including VanIty, VIbrant, Kerosene, Menyoo, Achievements, Real Car Logos (carswap.dll) and Spotify Radio), user-approved repositories, a script's explicit repository header, PortWatch's daily-cached catalog, and filtered GitHub repository searches identify candidate repositories. Name-search matches are suggestions until confirmed by a user or an exact release-binary hash.
- Windows file version resources, explicit Lua/Luau header metadata (e.g. `-- @version 1.2.3`), and SHA-256 matching of local files against published release assets are used when possible. Local file versions can differ from release tags. The details row identifies the evidence. Unknown versions are not guessed; use the release link to investigate them.
- For GitHub, the latest published stable release is used by default; if there are only prereleases, the latest prerelease is shown. Use Include prereleases to consider those releases too. This checks version numbers, not game/loader compatibility. "Preview ahead of stable" means the local prerelease is ahead of the selected stable release. "Version matches" means numeric local metadata equals a prerelease tag but does not establish the exact build. "Local version higher / verify" means file metadata appears higher, but the release tag may use a different numbering convention. None of these statuses recommends a downgrade.
- Match unknown versions is enabled by default. It optionally retrieves small release ZIPs or direct assets **into memory only**, hashes their matching binary or script, and discards the bytes on completion. No asset is installed, extracted into the game, or executed. Limits: 8 MiB per asset, five downloads per mod, 48 MiB total per check, up to 12 release records per repository. Large/older releases may remain unknown if the server cannot provide bounded ranges or the relevant files have no reliable version. Disable this option for metadata-only checks.
- Per-request timeouts and a two-minute overall online check limit, cancellation, daily catalog caching, cached icons and cached results prevent indefinite searches. The user may recheck manually. The app does not upload installed files or local paths; it sends file basenames as search terms for unmatched mods. 
- Mod links can open GitHub, aVIary listings, or GTAHub releases when enabled. Opening a release is not an endorsement of its safety; review its source, compatibility and installation instructions before downloading it.

Settings, optional icon/cache data and repository associations are saved under the user's AppData VItal/checker-data directory, never in the runner. On first launch, legacy profiles and custom repository associations may be imported from an adjacent VItal-data/settings.json; old install/update settings are ignored. Existing mods and backups remain untouched.

## Large packages and installer manifests

- Real Car Logos (carswap.dll) is checked as a package, not as a reusable loader DLL. The installer records SHA-256 hashes in the adjacent carswap/logos-sauvegarde/liste.json. VItal confirms the current loader matches that record, compares all recorded patch hashes against the official logos.pak header, and checks that installed patch file sizes agree. It does not hash gigabytes of carpatch data or read/modify game archives. This identifies an installer-recorded release, not a fresh full rehash of every patch.
- Verified metadata from the official v1.7 and v1.8 releases is embedded (keyed by their release asset names, sizes and published SHA-256 digests) to avoid unnecessary range requests. Later versions can be checked using the same bounded remote ZIP metadata reader. A missing, modified or ambiguous installer record remains unknown.
- Other mods with large release ZIPs can be inspected via HTTP Range requests when Match unknown versions (bounded downloads) is enabled. The checker fetches only small blocks covering ZIP metadata and the relevant plugin/script, checks its SHA-256 and never downloads the complete large archive. Full-file responses to a range request are refused. Per-archive range reads are capped at 5 MiB and share the 48 MiB per-check budget. A binary match does not prove the version of a multi-file package; reused binaries may stay unknown or be marked "Binary current / verify package." Non-ZIP or unsupported/range-disabled archives can remain unknown.

## Build and verification

Go 1.23.12, standard library only. Run from this source directory on Linux or another shell with the Go toolchain:
`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o VItal.exe .`

Tests: `go test ./...`. Optional VITAL_CARSWAP_RANGE_LIVE=1 exercises the real GitHub package header via bounded HTTP ranges (network required). Optional VITAL_VIBRANT_FIXTURE and VITAL_STANCE_FIXTURE point to the private local ASI test builds for read-only version detection tests. Optional VITAL_VANITY_ART_FIXTURE points to the original GitHub logo PNG. Optional VITAL_APP_PE_FIXTURE points to a compiled Windows x64 GUI EXE for verification testing. Optional VITAL_CATALOG_FIXTURE points to saved public PortWatch HTML. The app is cross-compiled Windows GUI PE32+ x64; Windows interactive/actual runner and live application self-update testing remain required. The new sporty VItal wordmark and VI pulse icon are checked-in original artwork. brand.png is embedded; icon.png and VItal.ico include the matching Windows title-bar and taskbar icon. Run python make_resources.py to regenerate the Windows resource object after changing the icon or manifest. The executable is unsigned.
