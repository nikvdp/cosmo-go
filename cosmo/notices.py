#!/usr/bin/env python3
"""Collect exact source notices for the pinned Cosmo Go distribution, offline."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import struct

COSMO_REVISION = "3b5cef4ad7a0c6b5e7517491d97eaeae9565278c"
COSMO_ARCHIVE_SHA256 = "c76f8a6a17ef427da56d0e348e7c4651ce9d90573300ba75a87d1c81732381bb"
COSMO_INPUT_SHA256 = "c9a07a302eb9752bbe313ab3655f83fd6438494c1d546fcc360bb138f30542d7"
FAMILIES = (
    "ape", "libc", "third_party/compiler_rt", "third_party/double-conversion",
    "third_party/gdtoa", "third_party/musl", "third_party/nsync",
    "third_party/puff", "third_party/regex", "third_party/xed", "third_party/zlib",
)
SOURCE_SUFFIXES = {".go", ".c", ".h", ".s", ".S", ".cc", ".cpp"}
LEGAL_NAME = re.compile(r"^(?:LICENSE(?:\..*)?|COPYING(?:\..*)?|PATENTS|AUTHORS|NOTICE)$", re.I)
LEGAL_WORD = re.compile(r"copyright|permission|redistribut|licen[sc]e|warrant", re.I)
FULL_TERMS = re.compile(r"permission|redistribut|warrant|licensed under|all rights reserved", re.I)
COMMENTS = re.compile(r"/\*.*?\*/|^//[^\n]*(?:\n//[^\n]*)*", re.S | re.M)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def normalized_comment(block):
    """Remove comment framing, retaining the actual legal words and line order."""
    if block.startswith("/*"):
        block = block[2:-2]
    lines = []
    for line in block.splitlines():
        line = re.sub(r"^\s*(?://|\*) ?", "", line)
        line = line.strip().strip("│").strip()
        if not line or re.fullmatch(r"[╚╝╞╡═─└┘*\s-]+", line):
            if lines and lines[-1]:
                lines.append("")
            continue
        if "mode:" in line or "vi: set" in line:
            continue
        lines.append(line)
    return "\n".join(lines).strip()


def headers(path):
    text = path.read_text(encoding="utf-8", errors="strict")
    # Legal prologues precede executable code; do not collect comments in tests,
    # generated strings, or implementations as if they were licensing terms.
    boundary = text.find("\npackage ") if path.suffix == ".go" else text.find("#include")
    prefix = text[:boundary if boundary >= 0 else 65536]
    for match in COMMENTS.finditer(prefix):
        block = normalized_comment(match.group())
        if LEGAL_WORD.search(block) and FULL_TERMS.search(block):
            yield block


def source_files(root, directories):
    for directory in directories:
        for path in sorted((root / directory).rglob("*")):
            parts = path.relative_to(root).parts
            if (not path.is_file() or path.suffix not in SOURCE_SUFFIXES
                    or any(p in {"test", "tests", "testdata", "_gen"} for p in parts)
                    or path.name.endswith("_test.go")
                    or "cosmonotices" in parts):
                continue
            yield path


def legal_files(root, directories):
    for directory in directories:
        for path in sorted((root / directory).rglob("*")):
            if path.is_file() and path.suffix not in SOURCE_SUFFIXES and LEGAL_NAME.fullmatch(path.name):
                yield path


class Collection:
    def __init__(self):
        self.entries = {}

    def add(self, origin, text):
        text = text.strip() + "\n"
        self.entries.setdefault(text, set()).add(origin)

    def file(self, root, path, label):
        self.add(f"{label}/{path.as_posix()}", (root / path).read_text(encoding="utf-8"))

    def render(self):
        chunks = []
        for text, origins in sorted(self.entries.items(), key=lambda e: sorted(e[1])):
            chunks.append("\n" + "=" * 72 + "\nSources: " + ", ".join(sorted(origins))
                          + "\nText SHA-256: " + digest(text.encode()) + "\n\n" + text)
        return "".join(chunks)


def archive_notices(path):
    """Retain each shipped ELF .notice, including archive-only components."""
    data = path.read_bytes()
    if not data.startswith(b"!<arch>\n"):
        raise ValueError(f"not an archive: {path.name}")
    longnames = b""
    offset = 8
    while offset < len(data):
        header = data[offset:offset + 60]
        if len(header) != 60 or header[58:] != b"`\n":
            raise ValueError(f"bad archive header: {path.name}")
        size = int(header[48:58])
        body = data[offset + 60:offset + 60 + size]
        name = header[:16].decode("ascii").strip()
        offset += 60 + size + size % 2
        if name == "//":
            longnames = body
        if name.startswith("/") and name[1:].isdigit():
            name = longnames[int(name[1:]):].split(b"/\n", 1)[0].decode("utf-8")
        if not body.startswith(b"\x7fELF"):
            continue
        if body[4:6] != b"\x02\x01":
            raise ValueError("expected little-endian ELF64 runtime objects")
        table = struct.unpack_from("<Q", body, 40)[0]
        step, count, string_index = struct.unpack_from("<HHH", body, 58)
        sections = [struct.unpack_from("<IIQQQQIIQQ", body, table + i * step) for i in range(count)]
        strings = sections[string_index]
        strings = body[strings[4]:strings[4] + strings[5]]
        for section in sections:
            if strings[section[0]:].split(b"\0", 1)[0] == b".notice":
                text = body[section[4]:section[4] + section[5]].decode("utf-8").replace("\0", "\n")
                yield name.rstrip("/"), text.strip()


def collect_go(root, compiler):
    collection = Collection()
    for path in (Path("LICENSE"), Path("PATENTS")):
        collection.file(root, path, "Go")
    directories = ["src"]
    for path in source_files(root, directories):
        relative = path.relative_to(root)
        if not compiler and (relative.parts[1] == "cmd" or relative.parts[1:4] == ("crypto", "internal", "boring")):
            continue
        for block in headers(path):
            # Ordinary Go BSD pointers are covered by LICENSE above, but do not
            # discard source-specific third-party permission or disclaimer text.
            if "Use of this source code is governed by a BSD-style" in block and not re.search(r"permission|redistribut|warrant", block, re.I):
                continue
            collection.add("Go/" + relative.as_posix(), block)
    for path in legal_files(root, directories):
        relative = path.relative_to(root)
        if "testdata" in relative.parts or ("_gen" in relative.parts and not compiler):
            continue
        if not compiler and (relative.parts[1] == "cmd" or relative.parts[1:4] == ("crypto", "internal", "boring")):
            continue
        collection.file(root, relative, "Go")
    for name in ("NOTICE", "LICENSE.mozilla"):
        path = Path("src/crypto/x509/internal/cosmoroots") / name
        if not (root / path).is_file():
            raise ValueError(f"missing certificate notice input: {path}")
        collection.file(root, path, "Go")
    collection.file(root, Path("lib/time/README"), "Go")
    return collection


def collect_runtime(source, sdk):
    collection = Collection()
    collection.file(source, Path("LICENSE"), "Cosmopolitan")
    for path in source_files(source, FAMILIES):
        for block in headers(path):
            collection.add("Cosmopolitan/" + path.relative_to(source).as_posix(), block)
    for path in legal_files(source, FAMILIES):
        collection.file(source, path.relative_to(source), "Cosmopolitan")
    for cpu in ("x86_64", "aarch64"):
        archive = Path(cpu + "-linux-cosmo/lib/libcosmo.a")
        for member, text in archive_notices(sdk / archive):
            collection.add("SDK/" + archive.as_posix() + "(" + member + ")", text)
    # compiler_rt expresses its complete NCSA terms in assembly, not a comment.
    path = Path("third_party/compiler_rt/comprt.S")
    text = (source / path).read_text(encoding="utf-8")
    match = re.search(r'\.asciz\s+"\\n\\n\\\n(.*)"\s*$', text, re.S)
    if not match:
        raise ValueError("compiler_rt full terms not found")
    collection.add("Cosmopolitan/" + path.as_posix(), match.group(1).replace('\\"', '"'))
    return collection


def generate(root, source, sdk, out):
    source_paths = {Path("LICENSE"), Path("tool/build/apelink.c"), Path("tool/build/fixupobj.c")}
    source_paths.update(p.relative_to(source) for p in source_files(source, FAMILIES))
    source_paths.update(p.relative_to(source) for p in legal_files(source, FAMILIES)
                        if not any(part in {"test", "tests", "testdata", "_gen"}
                                   for part in p.relative_to(source).parts))
    source_hash = hashlib.sha256()
    for path in sorted(source_paths):
        source_hash.update(path.as_posix().encode() + b"\0" + hashlib.sha256((source / path).read_bytes()).digest())
    if source_hash.hexdigest() != COSMO_INPUT_SHA256:
        raise ValueError("Cosmopolitan notice source differs from the pinned public source")
    pins = {}
    for line in (root / "cosmo/sdk.sha256").read_text().splitlines():
        if not line.strip():
            continue
        expected, name = line.split(maxsplit=1)
        if digest((sdk / name).read_bytes()) != expected:
            raise ValueError(f"SDK input differs from pinned distribution: {name}")
        pins[name] = expected
    runtime = collect_runtime(source, sdk).render()
    identity = ("THIRD-PARTY NOTICES\n\n"
                "Cosmo Go is an independent fork, not an official Go distribution.\n"
                "This collection covers the toolchain baseline, not arbitrary application dependencies.\n"
                "Some listed baseline components may not be linked into an individual program.\n"
                "Identical terms are grouped; source references identify their original locations.\n\n"
                "Cosmopolitan source: https://github.com/jart/cosmopolitan/tree/" + COSMO_REVISION + "\n"
                "Runtime sources include local changes from cosmo/zipos.patch; original notices retained.\n")
    application = (identity + "\nAPPLICATION BASELINE\n"
                   "This does not include the separate GNU linker programs used to build applications.\n"
                   + collect_go(root, False).render() + runtime)
    compiler = (identity + "\nSINGLE-FILE COMPILER\n"
                "Separate native tools: GNU ld/BFD, libctf, libsframe and libiberty; Cosmopolitan apelink, fixupobj and APE loaders.\n"
                "Includes source and tools not normally linked into user applications.\n"
                + collect_go(root, True).render() + runtime)
    native_tools = Collection()
    for name in ("tool/build/apelink.c", "tool/build/fixupobj.c"):
        for block in headers(source / name):
            native_tools.add("Cosmopolitan/" + name, block)
    compiler += native_tools.render()
    gnu = root / "cosmo/licenses/gnu-linkers.txt"
    compiler += "\n" + "=" * 72 + "\n" + gnu.read_text(encoding="utf-8")
    compiler += "\n" + "=" * 72 + "\n" + (root / "cosmo/licenses/binutils-libraries.txt").read_text(encoding="utf-8")
    compiler += "\n" + "=" * 72 + "\nSDK/LICENSE.gpl3\n\n" + (sdk / "LICENSE.gpl3").read_text(encoding="utf-8")
    out.mkdir(parents=True, exist_ok=True)
    (out / "application.txt").write_text(application, encoding="utf-8", newline="\n")
    (out / "compiler.txt").write_text(compiler, encoding="utf-8", newline="\n")
    inventory = {
        "cosmopolitan_revision": COSMO_REVISION,
        "cosmopolitan_archive_sha256": COSMO_ARCHIVE_SHA256,
        "cosmopolitan_legal_input_sha256": source_hash.hexdigest(),
        "sdk_inputs": pins,
        "application_sha256": digest(application.encode()),
        "compiler_sha256": digest(compiler.encode()),
        "sdk_archives": {cpu: digest((sdk / (cpu + "-linux-cosmo/lib/libcosmo.a")).read_bytes())
                         for cpu in ("x86_64", "aarch64")},
    }
    (out / "manifest.json").write_text(json.dumps(inventory, sort_keys=True, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for argument in ("go_root", "cosmopolitan_source", "stock_sdk", "output"):
        parser.add_argument(argument, type=Path)
    args = parser.parse_args()
    generate(args.go_root.resolve(), args.cosmopolitan_source.resolve(), args.stock_sdk.resolve(), args.output.resolve())
