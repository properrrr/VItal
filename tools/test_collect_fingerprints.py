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
        self.assertEqual(self.apply([release]), 1)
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


if __name__ == "__main__":
    unittest.main()
