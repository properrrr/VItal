import os
import tempfile
from pathlib import Path
from urllib.error import HTTPError
from unittest.mock import patch
import collect_fingerprints as collector
import hashlib
import io
import json
import struct
import unittest
import zipfile
import contextlib

from collect_fingerprints import update, asset_url


class Collection(unittest.TestCase):
    def setUp(self):
        self.mod = {"repo": "dev/example", "paths": ["example.asi"]}
        self.files = {}

    def release(self, tag, files):
        buf = io.BytesIO()
        with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as z:
            for path, content in files.items():
                z.writestr(path, content)
        data = buf.getvalue()
        link = f"https://github.com/{self.mod['repo']}/releases/download/{tag}/mod.zip"
        self.files[link] = data
        return {"tag_name": tag, "assets": [{"name": "mod.zip", "browser_download_url": link,
                "size": len(data), "digest": "sha256:"+hashlib.sha256(data).hexdigest()}]}

    def download(self, url, limit):
        data = self.files[url]
        return io.BytesIO(data), len(data), hashlib.sha256(data).hexdigest()

    def apply(self, releases):
        with contextlib.redirect_stdout(io.StringIO()):
            return update(self.mod, releases, self.download)

    def test_vice_living_archive_limits(self):
        self.mod = {"repo": "pictoe/vice-living", "paths": ["viceliving.asi"]}
        files = {"mods/ViceLiving.asi": b"client", "plugins/ViceLivingLink.asi": b"helper"}
        files.update({f"pictures/{i}": b"" for i in range(10000)})
        release = self.release("v1.27.1", files)
        asset = release["assets"][0]
        self.assertEqual(self.apply([release]), 0)
        self.mod.pop("fingerprints")
        old = asset["browser_download_url"]
        asset["name"] = "ViceLiving.zip"
        asset["browser_download_url"] = old.replace("mod.zip", asset["name"])
        self.files[asset["browser_download_url"]] = self.files.pop(old)
        self.assertEqual(self.apply([release]), 0)
        self.assertEqual([r["sha256"] for r in self.mod["fingerprints"]],
                         [hashlib.sha256(b"client").hexdigest()])
        self.mod.pop("fingerprints")
        asset.pop("digest")
        self.assertEqual(self.apply([release]), 1)

    def test_zip_entry_boundary(self):
        # Exercise ZIP64 entry counts without allocating 100,000 payloads.
        stream = io.BytesIO()
        with zipfile.ZipFile(stream, "w") as z:
            for i in range(99_999):
                z.writestr(str(i), b"")
            z.writestr("plugins/example.asi", b"client")
        found = list(collector.from_zip(stream, {"example.asi"}, False))
        self.assertEqual(found, [("example.asi", hashlib.sha256(b"client").hexdigest())])
        with zipfile.ZipFile(stream, "a") as z:
            z.writestr("extra", b"")
        with self.assertRaisesRegex(ValueError, "too many entries"):
            list(collector.from_zip(stream, {"example.asi"}, False))

    def test_gtahub_redirect(self):
        from collect_fingerprints import Redirect, Request
        req = Request("https://git.gtahub.st/dev/mod/releases/download/v1/mod.zip")
        url = "https://lucia.st/git/dev/mod/v1/123/mod.zip"
        follow = Redirect().redirect_request
        self.assertEqual(follow(req, None, 302, "", {}, url).full_url, url)
        for bad in (url.replace("dev/", "other/"), url.replace("/v1/", "/v2/"),
                    url.replace("lucia.st", "example.com"), url.replace("https:", "http:")):
            with self.assertRaises(ValueError):
                follow(req, None, 302, "", {}, bad)

    def test_gtahub_release(self):
        item = self.release("v1", {"mods/example.asi": b"plugin"})
        asset = item["assets"][0]
        old = asset["browser_download_url"]
        url = old.replace("github.com", "git.gtahub.st")
        asset["browser_download_url"] = url
        asset.pop("digest")
        self.files[url] = self.files.pop(old)
        self.mod["repo"] = "gtahub:dev/example"
        self.assertEqual(self.apply([item]), 0)
        self.assertEqual(self.mod["fingerprints"][0]["sha256"], hashlib.sha256(b"plugin").hexdigest())
        for bad in (old, url.replace("/dev/", "/other/"), url.replace("/v1/", "/v2/")):
            with self.assertRaises(ValueError):
                asset_url(self.mod["repo"], "v1", {"browser_download_url": bad})

    def test_shared_and_idempotent(self):
        feed = [self.release(t, {r"runner\plugins\Example.ASI": b"same"}) for t in ("v1", "v2")]
        self.assertEqual(self.apply(feed), 0)
        self.files.clear()
        self.assertEqual(self.apply(feed), 0)
        records = self.mod["fingerprints"]
        self.assertEqual(len(records), 2)
        self.assertEqual(records[0]["sha256"], records[1]["sha256"])
        self.assertNotEqual(records[0]["tag"], records[1]["tag"])

    def test_reject_variants_and_unsafe_names(self):
        self.assertEqual(self.apply([self.release("v1", {"a/example.asi": "1", "b/example.asi": "2"}),
                                     self.release("v2", {"../example.asi": "3"})]), 2)
        self.assertNotIn("fingerprints", self.mod)

    def test_bad_digest(self):
        r = self.release("v1", {"example.asi": "test"})
        r["assets"][0]["digest"] = "sha256:"+"0"*64
        self.assertEqual(self.apply([r]), 1)
        self.assertNotIn("fingerprints", self.mod)

    def test_loader(self):
        self.mod = {"repo": "robin00795/gta6-real-car-logos", "paths": ["carswap.dll"]}
        manifest = json.dumps({"patches": [{"out":"x.carpatch","sha":"a"*64,"bytes":10}]}).encode()
        pak = struct.pack("<8sQ", b"LOGOPAK1",len(manifest))+manifest
        self.assertEqual(self.apply([self.release("v1", {"carswap.dll":"loader","logos.pak":pak})]), 0)
        self.assertEqual(self.mod["fingerprints"][0]["kind"], "carswap-v1")

    def test_reject_external_asset(self):
        with self.assertRaises(ValueError):
            asset_url("dev/example", "v1", {"browser_download_url":"https://other.example/package.zip"})

    def test_direct_asset(self):
        r = self.release("v1", {"x":"y"})
        a = r["assets"][0]
        a["name"] = "example.asi"
        a["browser_download_url"] = a["browser_download_url"].replace("mod.zip","example.asi")
        self.assertEqual(self.apply([r]), 0)
        self.assertEqual(self.mod["fingerprints"][0]["sha256"], a["digest"][7:])


class ReleaseFeeds(unittest.TestCase):
    @patch.dict(os.environ, {"VITAL_RELEASE_TOKEN": "test-token"})
    @patch("collect_fingerprints.build_opener")
    def test_auth_scope(self, opener):
        request = opener.return_value.open
        request.side_effect = lambda *a, **kw: io.BytesIO(b"[]")
        collector.releases("dev/example")
        req = request.call_args.args[0]
        self.assertEqual(req.get_header("Authorization"), "Bearer test-token")
        self.assertIn("Authorization", req.unredirected_hdrs)
        for host in ("gtahub", "codefloe", "gitlab"):
            collector.releases(host + ":dev/example")
            self.assertFalse(request.call_args.args[0].has_header("Authorization"))
        collector.fetch("https://github.com/dev/example/releases/download/v1/mod.zip", 32)[0].close()
        self.assertFalse(request.call_args.args[0].has_header("Authorization"))
        with self.assertRaises(ValueError):
            collector.fetch("https://api.github.com.example.org/repos/dev/example/releases?per_page=5",
                            32, github_feed=True)

    @patch("collect_fingerprints.time.sleep")
    @patch("collect_fingerprints.fetch")
    def test_retry(self, fetch, sleep):
        fetch.side_effect = [HTTPError("", 503, "", {}, None), TimeoutError(), (io.BytesIO(b"[]"),)]
        self.assertEqual(collector.releases("dev/example"), [])
        self.assertEqual(sleep.call_count, 2)
        fetch.side_effect = HTTPError("", 404, "", {}, None)
        with self.assertRaises(HTTPError):
            collector.releases("dev/missing")
        self.assertEqual(fetch.call_count, 4)

    @patch("collect_fingerprints.releases")
    def test_limit_preserves_records_and_other_hosts(self, releases):
        mods = [{"repo": r, "paths": ["mod.asi"]} for r in
                ("dev/a", "dev/b", "dev/c", "gtahub:dev/d")]
        mods[1]["fingerprints"] = [{"tag":"v1", "path":"mod.asi", "sha256":"a"*64}]
        releases.side_effect = [[], HTTPError("", 403, "", {"X-RateLimit-Remaining":"0"}, None), []]
        with tempfile.TemporaryDirectory() as folder, contextlib.chdir(folder), patch.dict(
                os.environ, {"GITHUB_STEP_SUMMARY":"summary", "GITHUB_OUTPUT":"output"}):
            registry = Path("mod-registry.json")
            registry.write_text(json.dumps({"schema":1, "mods":mods}))
            with contextlib.redirect_stdout(io.StringIO()):
                collector.main()
            self.assertEqual(json.loads(registry.read_text())["mods"], mods)
            self.assertEqual(releases.call_args.args[0], "gtahub:dev/d")
            self.assertIn("Checked 2/4", Path("summary").read_text())
            self.assertIn("HTTP 403", Path("summary").read_text())
            self.assertIn("incomplete=true", Path("output").read_text())


if __name__ == "__main__":
    unittest.main()
