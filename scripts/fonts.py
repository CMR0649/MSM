#!/usr/bin/env python3
"""Build the web font subsets used by MSM.

The source family is kept out of the repository. Generated woff2 files and the
licences are committed so a normal Go/frontend build needs no Python.
"""
import argparse
import os
import shutil
import sys

from fontTools import subset
from fontTools.ttLib import TTFont

WEIGHTS = ["Regular", "Medium", "Bold"]


def charset() -> set[str]:
    chars = {chr(c) for c in range(0x20, 0x7F)}
    # GB2312 level-1 hanzi (3755 characters), covers normal UI copy.
    for b1 in range(0xB0, 0xD8):
        for b2 in range(0xA1, 0xFF):
            try:
                chars.add(bytes([b1, b2]).decode("gb2312"))
            except UnicodeDecodeError:
                pass
    chars.update("，。！？；：、“”‘’（）《》【】「」『』—…·￥　")
    return chars


def build_subset(src: str, dst: str, chars: set[str]) -> None:
    font = TTFont(src)
    opts = subset.Options()
    opts.flavor = "woff2"
    opts.layout_features = ["*"]
    opts.name_IDs = ["*"]
    opts.name_languages = ["*"]
    opts.notdef_outline = True
    sub = subset.Subsetter(options=opts)
    sub.populate(unicodes=[ord(c) for c in chars if ord(c) <= 0xFFFF])
    sub.subset(font)
    font.flavor = "woff2"
    font.save(dst)


def build_full_woff2(src: str, dst: str) -> None:
    font = TTFont(src)
    font.flavor = "woff2"
    font.save(dst)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--noto", default="../NotoSansCJKsc", help="Noto Sans CJK SC folder")
    ap.add_argument("--maple", default="../MapleMono-Regular.ttf", help="Maple Mono TTF")
    ap.add_argument("--out", default="frontend/public/fonts", help="output folder")
    args = ap.parse_args()

    os.makedirs(args.out, exist_ok=True)
    chars = charset()
    print(f"charset: {len(chars)} characters")

    for weight in WEIGHTS:
        src = os.path.join(args.noto, f"NotoSansCJKsc-{weight}.otf")
        if not os.path.exists(src):
            print(f"missing {src}", file=sys.stderr)
            return 1
        dst = os.path.join(args.out, f"NotoSansCJKsc-{weight}.woff2")
        build_subset(src, dst, chars)
        print(f"{weight}: {os.path.getsize(dst) / 1024 / 1024:.2f} MB")

    maple_dst = os.path.join(args.out, "MapleMono-Regular.woff2")
    build_full_woff2(args.maple, maple_dst)
    print(f"Maple Mono: {os.path.getsize(maple_dst) / 1024:.0f} KB")

    noto_license = os.path.join(args.noto, "LICENSE")
    if os.path.exists(noto_license):
        shutil.copyfile(noto_license, os.path.join(args.out, "LICENSE-NotoSansCJK.txt"))

    maple = TTFont(args.maple)
    copyright_text = maple["name"].getDebugName(0) or "Copyright 2021 The Maple Mono Project Authors"
    license_text = maple["name"].getDebugName(13) or ""
    with open(os.path.join(args.out, "LICENSE-MapleMono.txt"), "w", encoding="utf-8") as f:
        f.write(copyright_text + "\n\n" + license_text + "\n")
    print("licences written")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
