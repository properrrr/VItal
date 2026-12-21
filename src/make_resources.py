"""Pack the checked-in Windows icon + manifest into a Go-compatible AMD64 COFF resource.

No C compiler or resource compiler is required. Windows resource IDs match
LoadIconW/LoadImageW in native_windows.go (group icon=1, manifest=1).
"""
from pathlib import Path
import struct as st

ico = Path("VItal.ico").read_bytes()
reserved, typ, count = st.unpack_from("<HHH", ico)
assert reserved == 0 and typ == 1 and 0 < count <= 64
group = bytearray(ico[:6])
icons = {}
for i in range(count):
    entry = ico[6 + i*16:6 + (i+1)*16]
    length, off = st.unpack_from("<II", entry, 8)
    assert len(entry) == 16 and length > 0 and off + length <= len(ico)
    image_id = i + 1
    group.extend(entry[:12] + st.pack("<H", image_id))
    icons[image_id] = ico[off:off+length]

# Resource directory format: integer type -> integer name -> language -> data.
resources = {3: icons, 14: {1: bytes(group)}, 24: {1: Path("app.manifest").read_bytes()}}
section = bytearray()
relocations = []
def reserve(n):
    off = len(section)
    section.extend(b"\0" * n)
    return off
def put32(off, v):
    st.pack_into("<I", section, off, v)
def align4():
    reserve((-len(section)) % 4)
def directory(items):
    off = reserve(16 + 8*len(items))
    st.pack_into("<HH", section, off+12, 0, len(items))
    for i, (key, value) in enumerate(sorted(items.items())):
        entry = off+16+8*i
        put32(entry, key)
        if isinstance(value, dict):
            child = directory(value)
            put32(entry+4, child | 0x80000000)
        else:
            align4()
            data_entry = reserve(16)
            put32(entry+4, data_entry)
            align4()
            blob = len(section)
            section.extend(value)
            put32(data_entry, blob)
            put32(data_entry+4, len(value))
            relocations.append(data_entry)
            align4()
    return off
root = {t: {n: {1033: v} for n,v in entries.items()} for t,entries in resources.items()}
assert directory(root) == 0
align4()

# COFF .rsrc with one root symbol and IMAGE_REL_AMD64_ADDR32NB relocations.
raw_off = 20 + 40
rel_off = raw_off + len(section)
rel = b"".join(st.pack("<IIH", r, 0, 3) for r in sorted(relocations))
sym_off = rel_off + len(rel)
header = st.pack("<HHIIIHH", 0x8664, 1, 0, sym_off, 1, 0, 0)
sh = st.pack("<8sIIIIIIHHI", b".rsrc\0\0\0", 0, 0, len(section), raw_off, rel_off, 0, len(relocations), 0, 0x40300040)
sym = st.pack("<8sIhHBB", b"root\0\0\0\0", 0, 1, 0, 3, 0)
Path("resources_windows_amd64.syso").write_bytes(header + sh + section + rel + sym + st.pack("<I", 4))
