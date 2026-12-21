# VItal by Proper v2.2.10 — Mod Update Checker

A portable, standalone native Windows x64 mod update checker for GTA VI runner installations. No mod installation, mod auto-update or mod removal engine. **VItal never changes game or mod files.** VItal itself can be updated with permission. It runs as the current user, not as administrator.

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
2. Select your runner folder (VODKA, LarpCity/MiniXS or another directory containing mods/plugins/scripts). You can select its mods/plugins/scripts directory instead; VItal locates its parent.
3. Check for updates. VItal scans root-level and bin-level mods, plugins and scripts for ASI, DLL, Lua and Luau files. Click a yellow **UPDATE AVAILABLE** button to open the specific GitHub release or independent directory listing, or select the row and click **Open release**. The actual installation is entirely manual.
4. Yellow update buttons remain visible after opening releases or declining the app update prompt. Confirmed mod alerts are remembered for unchanged local files and labeled with the last verification date while refreshing or if a network check fails. A changed mod, different repository or release channel is checked again. The app update announcement is cached as a tag only; installation always requires verified fresh release metadata. The header byline uses the supplied Bender Regular font rendered into a small high-resolution asset.
5. Filter the list using Installed mods, Updates available, Dependencies, or Other files. Known VISE, ViceHook, XInput, runtime components and disabled/helper files do not trigger individual searches. Unclassified nested DLLs or supporting scripts can be manually linked if appropriate.
6. For an ambiguous or unrecognized mod, paste the correct GitHub owner/repository or GitHub URL in the Repository URL field and press Save link. The checker retains that association for the selected runner.

## VItal application updates (separate from mod checks)

- The application checks its own public GitHub release feed every time it starts, independently of its mod scan. The header includes a manual **Check VItal updates** button. Only stable, numerically newer releases are considered.
- The official publisher is `properrrr/VItal`. A missing or unavailable release feed does not prevent normal mod checking.
- Publish a public GitHub release with tag `v2.2.10` and link the versioned executable asset `VItal-v2.2.10.exe` (repeat the convention for every next release). The GitHub-provided SHA-256 asset digest is used when available. Attach the matching `VItal-v2.2.10.exe.sha256` file as a fallback. A bare hexadecimal SHA-256 digest or a standard sha256sum line for that EXE is accepted.
- When a verified newer release is found, VItal asks permission. If accepted, it downloads the versioned EXE into memory (up to 64 MiB), verifies its size and SHA-256 and checks that it is a Windows x64 GUI executable. It then stages the file next to the running application, starts a copy of the current executable as an update helper, closes VItal, replaces it, and relaunches the new version under its latest versioned filename (custom names are retained). It does not run an installer or require elevation. The previous EXE is temporarily preserved next to it with a unique .previous-...exe filename, then removed after successful GUI startup if its hash matches the updater helper. Matching backups from prior updates can also be cleaned up while their helper still exists; unverified backups are left alone. If replacement or immediate process launch fails, the helper attempts to restore the original. If the app folder is not writable, auto-update fails safely; use a writable folder or download manually.
- Only the fixed publisher's HTTPS GitHub release assets are eligible for automatic application updates. The app updater never treats a mod repository as a trusted VItal update source. A release without a valid asset/checksum offers its official release page instead. Checksums protect download integrity but are not an independent publisher signature; the program is unsigned.
- The update replaces the old executable with the latest versioned filename when the original uses the official VItal-vX.Y.Z.exe naming convention. Existing shortcuts pointing at an older filename may need updating. Custom filenames stay unchanged. A conflicting destination is never overwritten. Runner settings and cached mod mappings are kept in AppData. There is no automatic modification of game files.
- The update flow and rollback logic have automated tests. The Windows updater helper, UI and first actual published end-to-end update still need Windows testing before broad distribution.

## Repository policy

Starting with v2.2.5, repository, release and artwork retrieval is restricted to GitHub and its approved asset hosts. The PortWatch catalog is read only for GitHub repository suggestions. Previous non-GitHub provider integration has been removed; unsupported saved mappings, catalog candidates and cached release results are ignored. The public aVIary registry on GitHub supplies an optional metadata-only fallback when no GitHub release is available. Only literal installed filenames and version labels are interpreted; external asset URLs and installer instructions are ignored. Results link to the independent directory listing, not an unsupported repository. Versions are directory-reported and may lag the author; ambiguous matches and unknown installed versions do not generate confirmed alerts.

## Version and source evidence

- If a native ASI/DLL lacks a Windows version resource, VItal reads bounded PE data sections without loading or executing the plugin. It recognizes a product-specific banner or directly adjacent NUL-terminated mod-name/version strings (ASCII or UTF-16LE); conflicting candidates are left unknown. VIbrant's banner is supported specifically, including the RP build suffix (the "-vise" integration suffix is not a version). VI-Stance's adjacent name/version constants are also supported. Arbitrary dependency version numbers are not treated as mod versions. Private/custom builds are identified without presenting an upstream release as a safe downgrade.
- Project logos are selected from their own README and repository artwork, not the developer's profile avatar. VanIty uses its canonical VanIty-Logo.png; a small fallback from that verified project logo is bundled. 64px cached thumbnails are anti-aliased to 40px display size. The application wordmark is also anti-aliased with more header spacing.

- Exact known filenames (including VanIty, VIbrant, Kerosene, Menyoo, Achievements, Real Car Logos (carswap.dll) and Spotify Radio), user-approved repositories, a script's explicit repository header, PortWatch's daily-cached catalog, and filtered GitHub repository searches identify candidate repositories. Name-search matches are suggestions until confirmed by a user or an exact release-binary hash.
- Windows file version resources, explicit Lua/Luau header metadata (e.g. `-- @version 1.2.3`), and SHA-256 matching of local files against published release assets are used when possible. Local file versions can differ from release tags. The details row identifies the evidence. Unknown versions are not guessed; use the release link to investigate them.
- The latest published stable release is used by default; if there are only prereleases, the latest prerelease is shown. Use Include prereleases to consider those releases too. This checks version numbers, not game/loader compatibility. "Preview ahead of stable" means the local prerelease is ahead of the selected stable release. "Same version / channel unclear" means numeric local metadata equals a prerelease tag but does not establish the exact build. "Local version higher / verify" means file metadata appears higher, but the release tag may use a different numbering convention. None of these statuses recommends a downgrade.
- Match unknown versions is enabled by default. It optionally retrieves small release ZIPs or direct assets **into memory only**, hashes their matching binary or script, and discards the bytes on completion. No asset is installed, extracted into the game, or executed. Limits: 8 MiB per asset, five downloads per mod, 48 MiB total per check, up to 12 release records per repository. Large/older releases may remain unknown if the server cannot provide bounded ranges or the relevant files have no reliable version. Disable this option for metadata-only checks.
- Per-request timeouts and a two-minute overall online check limit, cancellation, daily catalog caching, cached icons and cached results prevent indefinite searches. The user may recheck manually. The app does not upload installed files or local paths; it sends file basenames as search terms for unmatched mods. 
- Only GitHub release/repository URLs are opened. Opening a release is not an endorsement of its safety; review its source, compatibility and installation instructions before downloading it.

Settings, optional icon/cache data and repository associations are saved under the user's AppData VItal/checker-data directory, never in the runner. On first launch, legacy profiles and custom repository associations may be imported from an adjacent VItal-data/settings.json; old install/update settings are ignored. Existing mods and backups remain untouched.

## Large packages and installer manifests

- Real Car Logos (carswap.dll) is checked as a package, not as a reusable loader DLL. The installer records SHA-256 hashes in the adjacent carswap/logos-sauvegarde/liste.json. VItal confirms the current loader matches that record, compares all recorded patch hashes against the official logos.pak header, and checks that installed patch file sizes agree. It does not hash gigabytes of carpatch data or read/modify game archives. This identifies an installer-recorded release, not a fresh full rehash of every patch.
- Verified metadata from the official v1.7 and v1.8 releases is embedded (keyed by their release asset names, sizes and published SHA-256 digests) to avoid unnecessary range requests. Later versions can be checked using the same bounded remote ZIP metadata reader. A missing, modified or ambiguous installer record remains unknown.
- Other mods with large release ZIPs can be inspected via HTTP Range requests when Match unknown versions (bounded downloads) is enabled. The checker fetches only small blocks covering ZIP metadata and the relevant plugin/script, checks its SHA-256 and never downloads the complete large archive. Full-file responses to a range request are refused. Per-archive range reads are capped at 5 MiB and share the 48 MiB per-check budget. A binary match does not prove the version of a multi-file package; reused binaries may stay unknown or be marked "Binary current / verify package." Non-ZIP or unsupported/range-disabled archives can remain unknown.

## Build and verification

Go 1.23.12, standard library only. Run from this source directory on Linux or another shell with the Go toolchain:
`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o VItal.exe .`

Tests: `go test ./...`. Optional VITAL_CARSWAP_RANGE_LIVE=1 exercises the real GitHub package header via bounded HTTP ranges (network required). Optional VITAL_VIBRANT_FIXTURE and VITAL_STANCE_FIXTURE point to the private local ASI test builds for read-only version detection tests. Optional VITAL_VANITY_ART_FIXTURE points to the original GitHub logo PNG. Optional VITAL_APP_PE_FIXTURE points to a compiled Windows x64 GUI EXE for verification testing. Optional VITAL_CATALOG_FIXTURE points to saved public PortWatch HTML. The app is cross-compiled Windows GUI PE32+ x64; Windows interactive/actual runner and live application self-update testing remain required. The new sporty VItal wordmark and VI pulse icon are checked-in original artwork. brand.png is embedded; icon.png and VItal.ico include the matching Windows title-bar and taskbar icon. Run python make_resources.py to regenerate the Windows resource object after changing the icon or manifest. The executable is unsigned.
