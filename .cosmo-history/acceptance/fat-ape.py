#!/usr/bin/env python3
"""Report the native Go programs inside an Actually Portable Executable.

usage: fat-ape.py FILE

Prints one JSON object. Exits 0 only if FILE holds a Go program for both
amd64 and arm64, 1 if it does not, and 2 on bad usage. FILE is only read.

The programs are found the way Cosmopolitan's loader finds them: from the
ELF headers written as shell printf statements in the first 8192 bytes.
The loaders that are also embedded in the file are therefore not counted.
"""
import hashlib
import json
import re
import struct
import sys

MACHINES = {62: "amd64", 183: "arm64"}
ESCAPE = re.compile(rb"\\([0-7]{1,3})")


def payload(data, ehdr):
    if ehdr[4] != 2 or ehdr[5] != 1:
        raise ValueError("not a 64-bit little-endian ELF header")
    kind, machine = struct.unpack_from("<HH", ehdr, 16)
    entry, phoff = struct.unpack_from("<QQ", ehdr, 24)
    phentsize, phnum = struct.unpack_from("<HH", ehdr, 54)
    if kind != 2 or machine not in MACHINES or phentsize != 56:
        raise ValueError("unsupported ELF header")
    if phoff + phnum * 56 > len(data):
        raise ValueError("program headers are outside the file")
    digest = hashlib.sha256()
    loads, body, entry_ok = [], [], False
    for i in range(phnum):
        ptype, flags, off, vaddr, _, filesz, memsz, _ = struct.unpack_from(
            "<IIQQQQQQ", data, phoff + i * 56)
        if ptype != 1:
            continue
        if off + filesz > len(data):
            raise ValueError("segment is outside the file")
        segment = data[off:off + filesz]
        digest.update(segment)
        body.append(segment)
        entry_ok |= bool(flags & 1) and vaddr <= entry < vaddr + filesz
        loads.append({"offset": off, "vaddr": vaddr, "filesz": filesz,
                      "memsz": memsz, "flags": flags})
    goarch = {m.decode() for s in body if b"\xff Go buildinf:" in s
              for m in re.findall(rb"\nbuild\tGOARCH=(\w+)\n", s)}
    arch = MACHINES[machine]
    return {
        "arch": arch,
        "e_machine": machine,
        "entry": entry,
        "entry_in_executable_segment": entry_ok,
        "phoff": phoff,
        "loads": loads,
        "loads_sha256": digest.hexdigest(),
        "go_goarch": sorted(goarch),
        "ok": entry_ok and goarch == {arch},
    }


def main():
    if len(sys.argv) != 2:
        sys.stderr.write(__doc__)
        return 2
    with open(sys.argv[1], "rb") as f:
        data = f.read()
    result = {"file": sys.argv[1], "size": len(data),
              "sha256": hashlib.sha256(data).hexdigest(),
              "fat": False, "payloads": [], "error": None}
    try:
        if not data.startswith(b"MZqFpD='"):
            raise ValueError("not an Actually Portable Executable")
        for m in re.finditer(rb"printf '([^']*)'", data[:8192]):
            ehdr = ESCAPE.sub(lambda e: bytes([int(e[1], 8) & 255]), m[1])
            if len(ehdr) >= 64 and ehdr.startswith(b"\x7fELF"):
                result["payloads"].append(payload(data, ehdr))
        result["fat"] = (
            sorted(p["arch"] for p in result["payloads"]) == ["amd64", "arm64"]
            and all(p["ok"] for p in result["payloads"]))
    except (ValueError, struct.error) as err:
        result["error"] = str(err)
    json.dump(result, sys.stdout, indent=2)
    print()
    return 0 if result["fat"] else 1


if __name__ == "__main__":
    sys.exit(main())
