"""Collect version evidence only for existing VItal registry mappings."""
import hashlib
import json
import os
import time
from collections import Counter
from urllib.error import HTTPError, URLError
import re
import struct
import tempfile
import zipfile
from pathlib import Path
from urllib.parse import quote, urlsplit, unquote
from urllib.request import Request, build_opener, HTTPRedirectHandler

from registry_fingerprint import ledger_digest

MB = 1 << 20
MAX_FILE = 64 * MB
MAX_ARCHIVE = 768 * MB
MAX_REGISTRY = 480 * 1024  # leave room for the client's cache envelope
TAG = re.compile(r"[a-zA-Z0-9][a-zA-Z0-9._+-]{0,95}")
PART = re.compile(r"[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}")
CAR = "robin00795/gta6-real-car-logos"
HOSTS = {"github.com", "release-assets.githubusercontent.com",
         "objects.githubusercontent.com", "codefloe.com", "gitlab.com", "git.gtahub.st"}


class Redirect(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        host = urlsplit(req.full_url).netloc
        allowed = {"release-assets.githubusercontent.com", "objects.githubusercontent.com"} if host == "github.com" else set()
        if host in HOSTS:
            allowed.add(host)
        u = urlsplit(newurl)
        # GTAHub redirects release files to its storage host. Require the
        # same owner, repository, release tag and filename on both URLs.
        if host == "git.gtahub.st" and u.netloc == "lucia.st" and not u.query and not u.fragment:
            source = urlsplit(req.full_url).path.split("/")
            dest = u.path.split("/")
            if (len(source) == 7 and source[3:5] == ["releases", "download"]
                    and len(dest) == 7 and dest[1] == "git" and dest[5].isdigit()
                    and dest[2:5] == [source[1], source[2], source[5]]
                    and dest[6] == source[6]):
                allowed.add("lucia.st")
        if u.scheme != "https" or u.netloc not in allowed:
            raise ValueError("unexpected redirect")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def fetch(url, limit, *, github_feed=False):
    req = Request(url, headers={"User-Agent": "VItal-registry"})
    if github_feed:
        if not re.fullmatch(r"https://api[.]github[.]com/repos/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/releases[?]per_page=5", url):
            raise ValueError("unexpected GitHub endpoint")
        token = os.environ.get("VITAL_RELEASE_TOKEN")
        if token:
            req.add_unredirected_header("Authorization", "Bearer " + token)
    total = 0
    digest = hashlib.sha256()
    f = tempfile.SpooledTemporaryFile(max_size=8 * MB)
    try:
        with build_opener(Redirect).open(req, timeout=60) as response:
            while chunk := response.read(MB):
                total += len(chunk)
                if total > limit:
                    raise ValueError("download exceeds limit")
                f.write(chunk)
                digest.update(chunk)
        f.seek(0)
        return f, total, digest.hexdigest()
    except Exception:
        f.close()
        raise


def releases(repo):
    host, name = ("github", repo) if ":" not in repo else repo.split(":", 1)
    parts = name.split("/")
    if not (2 <= len(parts) <= (12 if host == "gitlab" else 2)) or any(
            not PART.fullmatch(p) or ".." in p for p in parts):
        raise ValueError("invalid project")
    url = {
        "github": f"https://api.github.com/repos/{name}/releases?per_page=5",
        "gtahub": f"https://git.gtahub.st/api/v1/repos/{name}/releases?limit=5",
        "codefloe": f"https://codefloe.com/api/v1/repos/{name}/releases?limit=5",
        "gitlab": f"https://gitlab.com/api/v4/projects/{quote(name, safe='')}/releases?per_page=5",
    }[host]
    for attempt in range(3):
        try:
            with fetch(url, 4 * MB, github_feed=host == "github")[0] as stream:
                data = json.load(stream)
            break
        except HTTPError as err:
            err.close()
            if (err.code not in (500, 502, 503, 504) or attempt == 2
                    or err.headers.get("Retry-After") or err.headers.get("X-RateLimit-Remaining") == "0"):
                raise
        except (TimeoutError, URLError):
            if attempt == 2:
                raise
        time.sleep(2 ** attempt)
    if not isinstance(data, list):
        raise ValueError("invalid releases")
    return data[:5]


def asset_url(repo, tag, asset):
    if repo.startswith("gitlab:"):
        project = repo[7:]
        url = asset.get("direct_asset_url") or asset["url"]
        prefix = f"https://gitlab.com/{project}/-/"
        if not url.startswith((prefix+"uploads/", prefix+f"releases/{tag}/downloads/")):
            raise ValueError("external GitLab asset")
    else:
        url = asset["browser_download_url"]
        if repo.startswith("gtahub:"):
            base = "https://git.gtahub.st/" + repo.removeprefix("gtahub:")
        elif repo.startswith("codefloe:"):
            base = "https://codefloe.com/" + repo.removeprefix("codefloe:")
        else:
            base = "https://github.com/" + repo
        if not unquote(url).startswith(f"{base}/releases/download/{tag}/"):
            raise ValueError("unexpected asset path")
    u = urlsplit(url)
    if u.netloc not in HOSTS or u.query or u.fragment or ".." in unquote(u.path).split("/"):
        raise ValueError("invalid asset URL")
    return url


def ledger(stream):
    magic, length = struct.unpack("<8sQ", stream.read(16))
    if magic != b"LOGOPAK1" or not 0 < length <= 2 * MB:
        raise ValueError("unknown installer format")
    raw = stream.read(length)
    if len(raw) != length:
        raise ValueError("incomplete header")
    return ledger_digest(json.loads(raw)["patches"])


def matches(filename, paths, car):
    name = filename.replace("\\", "/").lower()
    if name.startswith("/") or any(p in ("", ".", "..") for p in name.split("/")):
        return []
    if car:
        return ["carswap.dll"] if name.split("/")[-1] == "logos.pak" else []
    return [p for p in paths if p != "carswap.dll" and
            (name == p or name.endswith("/"+p) or name == p.split("/")[-1])]


def from_zip(stream, paths, car, *, max_entries=10000):
    # Never extract to disk or run a mod, script or installer.
    with zipfile.ZipFile(stream) as archive:
        if len(archive.filelist) > max_entries:
            raise ValueError("too many entries")
        budget = 128 * MB
        for info in archive.infolist():
            found = matches(info.filename, paths, car)
            if not found or info.is_dir():
                continue
            if info.flag_bits & 1 or info.compress_type not in (0, 8):
                raise ValueError("unsupported ZIP entry")
            budget -= min(info.file_size, 2 * MB + 16) if car else info.file_size
            if budget < 0 or not info.file_size or (not car and info.file_size > MAX_FILE):
                raise ValueError("invalid member size")
            with archive.open(info) as src:
                if car:
                    digest = ledger(src)
                else:
                    data = src.read(MAX_FILE+1)
                    if len(data) != info.file_size:
                        raise ValueError("incomplete member")
                    digest = hashlib.sha256(data).hexdigest()
            for p in found:
                yield p, digest


def collect_asset(repo, tag, asset, paths, download):
    car = repo.lower() == CAR
    filename = asset["name"].lower()
    zipped = filename.endswith(".zip")
    if zipped and re.search(r"(^|[-_. ])(source|src|sdk|debug|linux|manager)([-_. ]|$)", filename):
        return
    direct = matches(filename, paths, car)
    if not zipped and not direct:
        return
    url = asset_url(repo, tag, asset)
    # Vice Living bundles thousands of images. Only its main, digest-backed
    # archive needs more space. Keep the decompressed member limits intact.
    vice = repo.lower() == "pictoe/vice-living" and filename == "viceliving.zip"
    if vice and not asset.get("digest"):
        raise ValueError("missing Vice Living asset digest")
    limit = 512 * MB if vice else MAX_ARCHIVE if car else (128 * MB if zipped else MAX_FILE)
    size = asset.get("size")
    if size is not None and not 0 < size <= limit:
        raise ValueError("asset too large")
    expected = asset.get("digest")
    if expected and not re.fullmatch("sha256:[a-f0-9]{64}", expected):
        raise ValueError("invalid digest")
    if direct and not car and expected and ":" not in repo and size:
        for p in direct:
            yield p, expected[7:]
        return
    stream, count, digest = download(url, limit)
    with stream:
        if not count or (size is not None and size != count) or (expected and expected != "sha256:"+digest):
            raise ValueError("asset verification failed")
        if zipped:
            yield from from_zip(stream, paths, car, max_entries=30000 if vice else 10000)
        else:
            for p in direct:
                yield p, ledger(stream) if car else digest


def reason(err):
    if isinstance(err, HTTPError):
        return f"HTTP {err.code}"
    return type(err).__name__


def update(mod, feed, download=fetch):
    repo = mod["repo"]
    paths = {p.lower() for p in mod["paths"] if p.lower().endswith((".dll", ".asi", ".lua", ".luau"))}
    records = list(mod.get("fingerprints", []))
    existing = {(f["path"].lower(), f["tag"]) for f in records}
    warnings = 0
    for release in feed:
        tag = release["tag_name"]
        if release.get("draft") or release.get("upcoming_release") or not TAG.fullmatch(tag):
            continue
        missing = {p for p in paths if (p, tag) not in existing}
        if not missing:
            continue
        assets = release.get("assets", [])
        if isinstance(assets, dict):
            assets = assets.get("links", [])
        try:
            if len(assets) > 40:
                raise ValueError("too many assets")
            found = {p: set() for p in missing}
            for asset in assets:
                for p, digest in collect_asset(repo, tag, asset, missing, download):
                    if p in found:
                        found[p].add(digest)
        except Exception as err:
            print(f"::warning::{repo} {tag} skipped ({reason(err)})")
            warnings += 1
            continue
        for p, hashes in sorted(found.items()):
            if len(hashes) != 1:
                print(f"::warning::{repo} {tag} has {len(hashes)} distinct matches for {p}")
                warnings += 1
                continue
            sha = next(iter(hashes))
            if any(f["sha256"] == sha and f["tag"] != tag for f in records):
                # Both tags are necessary: v2.4.8 rejects conflicting evidence.
                print(f"::warning::{repo} {tag} reuses an earlier file; retaining both tags for ambiguity detection")
            records.append(dict(kind="carswap-v1" if repo.lower() == CAR else "file",
                                path=p, tag=tag, sha256=sha))
            existing.add((p, tag))
            print(f"{repo} {tag} {p} recorded")
    if len(records) > 128:
        raise ValueError("128 fingerprints reached")
    if records:
        mod["fingerprints"] = records
    return warnings


def main():
    target = Path("mod-registry.json")
    registry = json.loads(target.read_bytes())
    if registry["schema"] != 1 or not 0 < len(registry["mods"]) <= 500:
        raise ValueError("incompatible registry")
    mods = registry["mods"]
    failures = Counter()
    stopped = set()
    checked = skipped = added = warnings = 0
    for mod in mods:
        repo = mod["repo"]
        host = repo.split(":", 1)[0] if ":" in repo else "github"
        if host in stopped:
            skipped += 1
            continue
        try:
            feed = releases(repo)
        except Exception as err:
            why = reason(err)
            failures[why] += 1
            if isinstance(err, HTTPError) and (err.code == 429 or
                    (err.code == 403 and (err.headers.get("X-RateLimit-Remaining") == "0"
                                          or err.headers.get("Retry-After"))) or
                    (err.code == 401 and host == "github" and os.getenv("VITAL_RELEASE_TOKEN"))):
                stopped.add(host)
                print(f"::warning::{repo} {why}. Deferring remaining {host} checks until next run.")
            else:
                print(f"::warning::{repo} unavailable ({why})")
            continue
        try:
            before = len(mod.get("fingerprints", []))
            warnings += update(mod, feed)
            added += len(mod.get("fingerprints", [])) - before
            checked += 1
        except Exception as err:
            failures[reason(err)] += 1
            print(f"::warning::{repo} processing failed ({reason(err)})")
    summary = (f"Checked {checked}/{len(mods)} projects. Added {added} fingerprints. "
               f"{failures.total()} failed, {skipped} deferred, {warnings} release warnings.")
    if failures:
        summary += " Failures by type: " + ", ".join(f"{k} ({v})" for k, v in failures.items())
    print(summary)
    if path := os.getenv("GITHUB_STEP_SUMMARY"):
        with open(path, "a", encoding="utf-8") as report:
            print(summary, file=report)
    if not checked:
        raise RuntimeError("all release feeds failed")
    if stopped or checked * 10 < len(mods) * 9:
        print("::warning::Incomplete refresh. Check the job summary for coverage.")
        if path := os.getenv("GITHUB_OUTPUT"):
            with open(path, "a", encoding="utf-8") as out:
                print("incomplete=true", file=out)
    output = (json.dumps(registry, indent=2, ensure_ascii=False)+"\n").encode()
    if len(output) > MAX_REGISTRY:
        raise ValueError("registry approaching client size limit")
    target.write_bytes(output)


if __name__ == "__main__":
    main()
