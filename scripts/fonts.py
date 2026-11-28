#!/usr/bin/env python3
"""Build the web font used by MSM.

The source family is kept out of the repository. The generated woff2 file and
the licence are committed so a normal Go/frontend build needs no Python.
"""
import argparse
import os

from fontTools.ttLib import TTFont


def build_full_woff2(src: str, dst: str) -> None:
    font = TTFont(src)
    font.flavor = "woff2"
    font.save(dst)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--maple", default="../MapleMono-Regular.ttf", help="Maple Mono TTF")
    ap.add_argument("--out", default="frontend/public/fonts", help="output folder")
    args = ap.parse_args()

    os.makedirs(args.out, exist_ok=True)

    maple_dst = os.path.join(args.out, "MapleMono-Regular.woff2")
    build_full_woff2(args.maple, maple_dst)
    print(f"Maple Mono: {os.path.getsize(maple_dst) / 1024:.0f} KB")

    maple = TTFont(args.maple)
    copyright_text = maple["name"].getDebugName(0) or "Copyright 2021 The Maple Mono Project Authors"
    with open(os.path.join(args.out, "LICENSE-MapleMono.txt"), "w", encoding="utf-8") as f:
        f.write(copyright_text + "\n")
    print("licence written")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
