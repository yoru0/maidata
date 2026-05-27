"""
Update &artist line in maidata.txt with chart constants from zetaraku data.

Format: [master/remaster] OriginalArtist  (or [master] if no remaster)
Idempotent: re-running overwrites the previous prefix.

Iterates over all `NN. <version>` folders in the repo root and matches each
folder's version against zetaraku's `sheet.version`.

Usage:
    python update_constants.py                       # all version folders
    python update_constants.py --version "FESTiVAL PLUS"  # one only
    python update_constants.py --dry-run             # preview only
"""

import argparse
import json
import re
import sys
import urllib.request
from pathlib import Path

DATA_URL = "https://dp4p6x0xfi5o9.cloudfront.net/maimai/data.json"
REPO_ROOT = Path(__file__).parent
CHARTS_ROOT = REPO_ROOT / "charts"

CONSTANT_PREFIX_RE = re.compile(r"^\[[\d./+]+\]\s*")
VERSION_FOLDER_RE = re.compile(r"^\d+\.\s+(.+)$")


def fetch_data():
    req = urllib.request.Request(
        DATA_URL, headers={"User-Agent": "maidata-updater/1.0"}
    )
    with urllib.request.urlopen(req) as resp:
        return json.load(resp)


def get_constants(song, version):
    master, remaster = None, None
    for sheet in song.get("sheets", []):
        if sheet.get("version") != version:
            continue
        diff = sheet.get("difficulty")
        if diff == "master":
            master = sheet.get("internalLevel")
        elif diff == "remaster":
            remaster = sheet.get("internalLevel")
    return master, remaster


def build_prefix(master, remaster):
    if master and remaster:
        return f"[{master}/{remaster}]"
    if master:
        return f"[{master}]"
    if remaster:
        return f"[{remaster}]"
    return None


def parse_file(path):
    text = path.read_text(encoding="utf-8-sig")
    lines = text.splitlines(keepends=True)
    title, artist_idx, artist_val = None, None, None
    for i, line in enumerate(lines):
        s = line.rstrip("\r\n")
        if s.startswith("&title="):
            title = s[len("&title=") :]
        elif s.startswith("&artist="):
            artist_idx, artist_val = i, s[len("&artist=") :]
    return lines, title, artist_idx, artist_val


def discover_version_folders():
    """Yield (version_name, folder_path) for each `NN. <version>` folder."""
    for folder in sorted(CHARTS_ROOT.iterdir()):
        if not folder.is_dir():
            continue
        m = VERSION_FOLDER_RE.match(folder.name)
        if m:
            yield m.group(1), folder


def process_version(version, root, by_title, dry_run):
    print(f"\n=== {version} ===")
    changed, skipped, missing, nochange = 0, 0, 0, 0

    for folder in sorted(root.iterdir()):
        if not folder.is_dir():
            continue
        file = folder / "maidata.txt"
        if not file.exists():
            print(f"  [no maidata] {folder.name}")
            continue

        lines, title, artist_idx, artist_val = parse_file(file)
        if title is None or artist_idx is None:
            print(f"  [malformed] {folder.name}")
            skipped += 1
            continue

        song = by_title.get(title)
        if not song:
            print(f"  [not in zetaraku] {title}")
            missing += 1
            continue

        master, remaster = get_constants(song, version)
        prefix = build_prefix(master, remaster)
        if not prefix:
            print(f"  [no {version} sheets] {title}")
            skipped += 1
            continue

        clean = CONSTANT_PREFIX_RE.sub("", artist_val)
        new_artist = f"{prefix} {clean}"
        if new_artist == artist_val:
            nochange += 1
            continue

        nl = "\r\n" if lines[artist_idx].endswith("\r\n") else "\n"
        lines[artist_idx] = f"&artist={new_artist}{nl}"
        print(f"  [change] {title}: {artist_val!r} -> {new_artist!r}")
        changed += 1

        if not dry_run:
            file.write_text("".join(lines), encoding="utf-8")

    print(
        f"  changed={changed} unchanged={nochange} skipped={skipped} missing={missing}"
    )
    return changed, nochange, skipped, missing


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument(
        "--version", help='Process only this version (e.g. "FESTiVAL PLUS")'
    )
    args = ap.parse_args()

    print(f"Fetching {DATA_URL}")
    data = fetch_data()
    by_title = {s["title"]: s for s in data["songs"]}
    print(f"Loaded {len(by_title)} songs from zetaraku")

    folders = list(discover_version_folders())
    if not folders:
        sys.exit("No `NN. <version>` folders found in repo root.")

    if args.version:
        folders = [(v, p) for v, p in folders if v == args.version]
        if not folders:
            sys.exit(f"No folder found for version: {args.version}")

    totals = [0, 0, 0, 0]
    for version, path in folders:
        c, n, s, m = process_version(version, path, by_title, args.dry_run)
        totals = [totals[0] + c, totals[1] + n, totals[2] + s, totals[3] + m]

    print(
        f"\nTOTAL: changed={totals[0]} unchanged={totals[1]} skipped={totals[2]} missing={totals[3]}"
    )
    if args.dry_run:
        print("(dry-run, nothing written)")


if __name__ == "__main__":
    main()
