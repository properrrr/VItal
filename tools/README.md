# Maintaining VItal's mod fingerprints

[Refresh mod fingerprints](https://github.com/properrrr/VItal/actions/workflows/registry-fingerprints.yml) is scheduled every two hours at 23 minutes past odd UTC hours, when its files or the registry change on main, and on manual dispatch. To request a check now, open the workflow, choose **Run workflow**, select **main** and run it. VItal v2.5.4 refreshes its local registry on the first scan after 24 hours. Choose **Update sources → Refresh mod registry** to fetch it sooner.

## Review discovered mods

[Review new mods](https://github.com/properrrr/VItal/actions/workflows/discover-mods.yml) scans every six hours. It combines [PortWatch VI](https://portwatch-vi.xyz/mods/), PortWatch, aVIary, GitHub and Codefloe. PortWatch VI's public snapshot is a fallback if its live feed fails. Each run checks up to 16 projects across the feeds, rotating the sample. This runs on GitHub and uses no API requests from the desktop app.

Open the [review queue](mod-review.md) and check each project's owner, release and installed filenames. Skip bundled libraries and unrelated scripts. Select **Run workflow** on **main**, choose **approve** and enter the comma-separated IDs of all wanted files for that project. Approval rechecks the release and file hashes before updating the registry. Use **refresh** if the release changed or **dismiss** to exclude the whole project from future scans. The queue holds up to 350 files. Discovery alone never adds a mod to the live registry.

## Register a project once

Add a reviewed project and literal installed filenames or runner-relative paths to [mod-registry.json](../mod-registry.json). Use `owner/project` for GitHub, `codefloe:owner/project` for Codefloe or `gitlab:group/project` for GitLab.com. A user's **Save link** stays on their PC. The workflow only reads listed projects.

For GTAHub, use `gtahub:owner/project` to collect release fingerprints. VItal 2.5.1 skips these registry entries. Enable GTAHub in **Update sources**, select the mod, paste its GTAHub project URL and choose **Save link** for the current runner.

## What the job checks

- It inspects the five most recent release entries per project, including prereleases. It keeps existing fingerprints and fills missing path/tag pairs. Use a new tag when replacing an asset. To refresh a corrected asset under an existing tag, review and remove the affected record first.
- It reads standalone plugins and scripts or matching members inside ZIPs. GitHub can supply a standalone file's SHA-256 directly. Real Car Logos uses the patch ledger in logos.pak because its loader may stay the same across releases.
- Packages are read as data. The job never installs or runs mod files. It uses public release endpoints and does not need VItal's publisher key.
- If a tag has multiple different binaries for the same path, the job skips that match. If two tags share identical bytes, it records both so v2.4.8 can reject the ambiguous version. A fingerprint identifies file contents, not the safety of the mod.
- Check the job log for skipped files, unavailable hosts and size limits. External GitLab downloads, installer-only releases and unsupported archives may require manual review. The workflow never edits repository mappings. A concurrent registry edit prevents a stale write.

The scheduled collector uses the temporary Actions token only for GitHub release metadata. Downloads and other hosts receive no credentials. Transient feed failures get at most two retries. A reported rate limit defers the affected source to the next run. The summary lists project coverage, new fingerprints and error counts. If a source was deferred or coverage fell below 90%, the job flags failure after publishing any verified additions. Individual missing or ambiguous files remain warnings.

## Local checks

Run `python3 tools/test_collect_fingerprints.py` to test offline. Run `python3 tools/collect_fingerprints.py` at the repository root to refresh the local registry and inspect `git diff -- mod-registry.json`. For an older release, use `python3 tools/registry_fingerprint.py v1.0.0 /path/to/mod.asi` on a verified file. Check that the resulting path agrees with the registered path.
