import hashlib
import io
import json
import unittest
import zipfile
from unittest.mock import patch
from pathlib import Path
from tempfile import TemporaryDirectory

import discover_mods as d


class Review(unittest.TestCase):
    def setUp(self):
        self.registry={"schema":1,"mods":[{"repo":"other/test","paths":["test.asi"]}]}
        self.repo="dev/example"
        self.release={"tag_name":"v1.0","assets":[]}
        self.row=[self.repo,"v1.0","test.asi","0"*64,["PortWatch"]]
        self.ident=d.key(self.row)
        self.rows={self.ident:self.row}

    def test_archive(self):
        buf=io.BytesIO()
        with zipfile.ZipFile(buf,"w") as z:
            for name in ("../escape.asi","bin/mods/Test.ASI","x/dup.dll","y/dup.dll","lib/helper.dll","setup.exe"):
                z.writestr(name,name)
        data=buf.getvalue()
        digest=hashlib.sha256(data).hexdigest()
        a={"name":"test.zip","size":len(data),"digest":"sha256:"+digest,
           "browser_download_url":"https://github.com/dev/example/releases/download/v1.0/test.zip"}
        self.release["assets"]=[a]
        read=lambda *_:(io.BytesIO(data),len(data),digest)
        self.assertEqual(list(d.inspect_release(self.repo,self.release,read)),["test.asi"])
        a["digest"]="sha256:"+"0"*64
        self.assertFalse(d.inspect_release(self.repo,self.release,read))

    def test_scan_is_queue_only(self):
        with TemporaryDirectory() as tmp, patch.object(d,"QUEUE",Path(tmp)/"queue"),patch.object(d,"REG",Path(tmp)/"reg"),patch.dict(d.os.environ,{"DECISION":"scan"}):
            initial=json.dumps(self.registry)
            d.REG.write_text(initial)
            with patch.object(d,"sources",return_value=[(self.repo,["PortWatch"]),("other/test",["GitHub"])]),patch.object(d,"latest",return_value=self.release),patch.object(d,"inspect_release",return_value={"test.asi":"0"*64}):
                d.main()
                first=d.QUEUE.read_text()
                d.main()
                self.assertEqual(first,d.QUEUE.read_text())
                self.assertEqual(initial,d.REG.read_text())
                self.assertIn("Shared filename",first)
                self.assertEqual(d.read_queue()[0],self.rows)

    def test_dismissal(self):
        dismissed=set()
        rows=d.decide(self.registry,self.rows,dismissed,"dismiss",{self.ident})
        self.assertFalse(d.scan(self.registry,rows,dismissed,[(self.repo,["PortWatch"])]))
        self.assertEqual(len(self.registry["mods"]),1)

    def test_approval(self):
        with patch.object(d,"latest",return_value=self.release),patch.object(d,"inspect_release",return_value={"test.asi":"0"*64}):
            self.assertFalse(d.decide(self.registry,self.rows,set(),"approve",{self.ident}))
        self.assertEqual(self.registry["mods"][-1]["fingerprints"][0]["sha256"],"0"*64)

    def test_replaced_file(self):
        with patch.object(d,"latest",return_value=self.release),patch.object(d,"inspect_release",return_value={"test.asi":"1"*64}):
            with self.assertRaises(ValueError):
                d.decide(self.registry,self.rows,set(),"approve",{self.ident})
        self.assertEqual(len(self.registry["mods"]),1)

    def test_invalid_decisions(self):
        for action,ids in [("approve",{"unknown"}),("approve",set()),("merge",{self.ident})]:
            with self.assertRaises(ValueError):
                d.decide(self.registry,self.rows,set(),action,ids)

if __name__=="__main__":
    unittest.main()
