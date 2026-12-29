# Maintaining VItal's mod fingerprints

[Refresh mod fingerprints](https://github.com/properrrr/VItal/actions/workflows/registry-fingerprints.yml) runs every six hours, when its files or the registry change on main, and on manual dispatch. To request a check now, open the workflow, choose **Run workflow**, select **main** and run it. VItal v2.4.8 refreshes its local registry on a scan after the 24-hour cache expires.

## Register a project once

Add a reviewed project and literal installed filenames or runner-relative paths to [mod-registry.json](../mod-registry.json). Use `owner/project` for GitHub, `codefloe:owner/project` for Codefloe or `gitlab:group/project` for GitLab.com. A user's **Save link** stays on their PC. The workflow only reads listed projects.

For GTAHub, use `gtahub:owner/project` to collect release fingerprints. VItal 2.5.1 skips these registry entries. Enable GTAHub in **Update sources**, select the mod, paste its GTAHub project URL and choose **Save link** for the current runner.

## What the job checks

- It inspects the five most recent release entries per project, including prereleases. It keeps existing fingerprints and fills missing path/tag pairs. Use a new tag when replacing an asset. To refresh a corrected asset under an existing tag, review and remove the affected record first.
- It reads standalone plugins and scripts or matching members inside ZIPs. GitHub can supply a standalone file's SHA-256 directly. Real Car Logos uses the patch ledger in logos.pak because its loader may stay the same across releases.
- Packages are read as data. The job never installs or runs mod files. It uses public release endpoints and does not need VItal's publisher key.
- If a tag has multiple different binaries for the same path, the job skips that match. If two tags share identical bytes, it records both so v2.4.8 can reject the ambiguous version. A fingerprint identifies file contents, not the safety of the mod.
- Check the job log for skipped files, unavailable hosts and size limits. External GitLab downloads, installer-only releases and unsupported archives may require manual review. The workflow never edits repository mappings. A concurrent registry edit prevents a stale write.

## Local checks

Run `python3 tools/test_collect_fingerprints.py` to test offline. Run `python3 tools/collect_fingerprints.py` at the repository root to refresh the local registry and inspect `git diff -- mod-registry.json`. For an older release, use `python3 tools/registry_fingerprint.py v1.0.0 /path/to/mod.asi` on a verified file. Check that the resulting path agrees with the registered path.
