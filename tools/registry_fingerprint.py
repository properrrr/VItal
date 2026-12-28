"""Print a registry entry for a trusted release file or an extracted logos.pak.
Read-only. No network, no access to installed games and no uploads.
"""
import argparse
import hashlib
import json
import re
import struct
from pathlib import Path

def digest(data):
    return hashlib.sha256(data).hexdigest()

def ledger_digest(patches):
    entries = {}
    if not 1 <= len(patches) <= 500:
        raise ValueError("Invalid patch count")
    for p in patches:
        name = p["out"].lower()
        sha = p["sha"].lower()
        size = p["bytes"]
        if not re.fullmatch(r"[a-z0-9_.-]+\.carpatch",name) or name in entries:
            raise ValueError("Invalid or duplicate patch")
        if not re.fullmatch("[0-9a-f]{64}",sha) or type(size) is not int or not 0 < size < 2**63:
            raise ValueError("Invalid patch checksum or size")
        entries[name] = f"{sha}:{size}"
    return digest(json.dumps(entries,sort_keys=True,separators=(",",":")).encode())

def record(tag,source):
    if not re.fullmatch("[a-zA-Z0-9][a-zA-Z0-9._+-]{0,95}",tag):
        raise ValueError("Invalid release tag")
    if source.name.lower()=="logos.pak":
        with source.open("rb") as f:
            magic,n = struct.unpack("<8sQ",f.read(16))
            if magic!=b"LOGOPAK1" or not 0 < n <= 2<<20:
                raise ValueError("Unknown package format")
            raw=f.read(n)
            if len(raw)!=n:
                raise ValueError("Incomplete package header")
            sha=ledger_digest(json.loads(raw)["patches"])
        return dict(kind="carswap-v1",path="carswap.dll",tag=tag,sha256=sha)
    if source.suffix.lower() not in (".dll",".asi",".lua",".luau") or source.name.lower()=="carswap.dll" or not 0<source.stat().st_size<=64<<20:
        raise ValueError("Expected a standalone plugin/script or logos.pak")
    return dict(kind="file",path=source.name.lower(),tag=tag,sha256=digest(source.read_bytes()))

if __name__=="__main__":
    cli=argparse.ArgumentParser(description=__doc__)
    cli.add_argument("tag")
    cli.add_argument("source",type=Path)
    args=cli.parse_args()
    print(json.dumps(record(args.tag,args.source),indent=2))
