#!/usr/bin/env python3
"""Extract the additional compiler-only grants from the verified Binutils source."""
import argparse
import hashlib
from pathlib import Path
import re
import tarfile

SHA256 = "15f5abd0db9cf8ea116f516a9ce12bc1cefef491ef9e50942868093d8f92a6f3"
EXTRA = {
    "bfd/hosts/x86-64linux.h", "ld/elf-hints-local.h", "libctf/ctf-qsort_r.c",
    "include/demangle.h", "include/dwarf2.h", "include/environ.h",
    "include/leb128.h", "include/longlong.h", "include/obstack.h",
    "include/safe-ctype.h", "include/same-inode.h", "include/timeval-utils.h",
    "include/xregex2.h",
}


def collect(archive, output):
    if hashlib.sha256(archive.read_bytes()).hexdigest() != SHA256:
        raise ValueError("Binutils source archive differs from the pinned 2.47 input")
    blocks = {}
    with tarfile.open(archive) as source:
        for member in source:
            path = member.name.removeprefix("binutils-2.47/")
            if not member.isfile() or not (path in EXTRA or
                    (path.startswith("libiberty/") and "/testsuite/" not in path and
                     Path(path).suffix in {".c", ".h"})):
                continue
            text = source.extractfile(member).read().decode("utf-8")
            boundary = text.find("#include")
            text = text[:boundary if boundary >= 0 else 8192]
            for match in re.finditer(r"/\*.*?\*/", text, re.S):
                block = match.group()[2:-2].strip()
                if not re.search("copyright", block, re.I) or not re.search(
                        "permission|licen[sc]e|redistribut|warrant", block, re.I):
                    continue
                # Retain exact legal words, normalizing only C comment framing.
                block = "\n".join(re.sub(r"^\s*\* ?", "", line).rstrip()
                                  for line in block.splitlines()).strip() + "\n"
                blocks.setdefault(block, []).append(path)
        terms = source.extractfile("binutils-2.47/libiberty/COPYING.LIB").read().decode("utf-8")
    text = ("ADDITIONAL GNU LINKER LIBRARY NOTICES (compiler only)\n\n"
            "The rebuilt linker links libiberty, libbfd, libctf, libsframe and bundled zlib.\n"
            "This conservative collection retains libiberty source grants, including\n"
            "source files not necessarily extracted into every target, plus distinct\n"
            "LGPL, linking-exception and BSD grants in the supporting headers/sources.\n"
            "These libraries are not copied into applications merely by invoking ld.\n"
            "Source: GNU Binutils 2.47, SHA-256 " + SHA256 + "\n"
            "Reproduce: python3 cosmo/binutils-notices.py binutils-2.47.tar.gz OUTPUT\n")
    for block, paths in sorted(blocks.items(), key=lambda item: sorted(item[1])):
        text += "\n" + "=" * 72 + "\nSources: " + ", ".join("binutils-2.47/" + p for p in sorted(paths)) + "\n\n" + block
    text += "\n" + "=" * 72 + "\nSource: binutils-2.47/libiberty/COPYING.LIB\n\n" + terms
    output.write_text(text, encoding="utf-8", newline="\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    collect(args.archive, args.output)
