#!/usr/bin/env python3
"""Prune old GitHub releases and tags after a stable release.

Rules (only runs for non-prerelease tags vMAJOR.MINOR.PATCH):
  1. Delete every prerelease / hyphenated beta release and remote tag (v*-*).
  2. For every minor line strictly older than the current (MAJOR, MINOR),
     keep only the single highest patch release/tag and delete the rest.
  3. Never delete drafts, the current tag, or tags in the current minor line.
"""

from __future__ import annotations

import argparse
import concurrent.futures
import json
import os
import re
import subprocess
import sys

SEMVER_STABLE_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")
SEMVER_PRERELEASE_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)-.+$")


def run(cmd: list[str], *, check: bool = True) -> str:
    res = subprocess.run(cmd, text=True, capture_output=True)
    if check and res.returncode != 0:
        raise RuntimeError(f"command failed ({res.returncode}): {' '.join(cmd)}\n{res.stderr.strip()}")
    return res.stdout


def parse_stable(tag: str) -> tuple[int, int, int] | None:
    m = SEMVER_STABLE_RE.match(tag)
    if not m:
        return None
    return int(m.group(1)), int(m.group(2)), int(m.group(3))


def is_prerelease_tag(tag: str) -> bool:
    return bool(SEMVER_PRERELEASE_RE.match(tag))


def compute_deletions(
    current_tag: str,
    releases: list[dict],
    remote_tags: set[str],
) -> tuple[list[dict], list[str]]:
    cur = parse_stable(current_tag)
    if cur is None:
        return [], []
    cur_minor = (cur[0], cur[1])

    all_tags = set(remote_tags)
    for rel in releases:
        t = rel.get("tag_name") or ""
        if t:
            all_tags.add(t)

    # For each strictly lower minor line, find the single highest patch to keep.
    by_minor: dict[tuple[int, int], list[tuple[int, str]]] = {}
    for tag in all_tags:
        sv = parse_stable(tag)
        if sv is None:
            continue
        minor = (sv[0], sv[1])
        if minor < cur_minor:
            by_minor.setdefault(minor, []).append((sv[2], tag))

    tags_to_delete: set[str] = set()
    for tag in all_tags:
        if tag == current_tag:
            continue
        if is_prerelease_tag(tag):
            tags_to_delete.add(tag)

    for minor, entries in by_minor.items():
        if len(entries) <= 1:
            continue
        entries.sort(key=lambda x: x[0])
        # Keep entries[-1] (highest patch); delete all lower patches in this minor line.
        for _, tag in entries[:-1]:
            if tag != current_tag:
                tags_to_delete.add(tag)

    releases_to_delete: list[dict] = []
    for rel in releases:
        if rel.get("draft"):
            continue
        tag = rel.get("tag_name") or ""
        if tag == current_tag:
            continue
        if rel.get("prerelease") or tag in tags_to_delete:
            releases_to_delete.append(rel)
            if tag:
                tags_to_delete.add(tag)

    remote_tags_to_delete = sorted(t for t in tags_to_delete if t in remote_tags and t != current_tag)
    releases_to_delete.sort(key=lambda r: r.get("tag_name") or "")
    return releases_to_delete, remote_tags_to_delete


def list_releases(repo: str) -> list[dict]:
    raw = run(["gh", "api", "--paginate", f"repos/{repo}/releases?per_page=100"])
    # --paginate concatenates JSON arrays across pages; decode sequentially.
    dec = json.JSONDecoder()
    idx = 0
    out: list[dict] = []
    n = len(raw)
    while idx < n:
        while idx < n and raw[idx].isspace():
            idx += 1
        if idx >= n:
            break
        chunk, idx = dec.raw_decode(raw, idx)
        if isinstance(chunk, list):
            out.extend(chunk)
    return out


def list_remote_tags(remote: str) -> set[str]:
    out = run(["git", "ls-remote", "--tags", remote])
    tags: set[str] = set()
    for line in out.splitlines():
        parts = line.split("\t", 1)
        if len(parts) != 2:
            continue
        ref = parts[1].strip()
        if ref.endswith("^{}") or not ref.startswith("refs/tags/"):
            continue
        tags.add(ref[len("refs/tags/"):])
    return tags


def delete_release(repo: str, rel: dict) -> str:
    rid = rel["id"]
    tag = rel.get("tag_name") or str(rid)
    run(["gh", "api", "-X", "DELETE", f"repos/{repo}/releases/{rid}"])
    return tag


def delete_remote_tags(remote: str, tags: list[str]) -> None:
    chunk_size = 50
    for i in range(0, len(tags), chunk_size):
        chunk = tags[i : i + chunk_size]
        run(["git", "push", remote, "--delete", *chunk])


def main() -> int:
    ap = argparse.ArgumentParser(description="Clean up prerelease and superseded minor patch releases/tags.")
    ap.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", ""), help="owner/repo")
    ap.add_argument("--current-tag", required=True, help="Current stable tag (e.g. v0.13.20)")
    ap.add_argument("--remote", default="origin", help="Git remote name")
    ap.add_argument("--dry-run", action="store_true", help="Print planned deletions without modifying remote")
    args = ap.parse_args()

    if parse_stable(args.current_tag) is None:
        print(f"Skipping cleanup for non-stable tag: {args.current_tag}")
        return 0

    repo = args.repo.strip()
    if not repo:
        repo = run(["gh", "repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner"]).strip()

    releases = list_releases(repo)
    remote_tags = list_remote_tags(args.remote)
    rels_del, tags_del = compute_deletions(args.current_tag, releases, remote_tags)

    print(
        f"Cleanup plan for {repo} (current={args.current_tag}): "
        f"{len(rels_del)} release(s), {len(tags_del)} remote tag(s) to delete."
    )
    if args.dry_run:
        kept_rels = sorted(
            (r.get("tag_name") or "")
            for r in releases
            if r not in rels_del and not r.get("draft")
        )
        print("DELETE RELEASES:", [r.get("tag_name") for r in rels_del])
        print("DELETE TAGS:", tags_del)
        print("KEEP RELEASES:", kept_rels)
        return 0

    if rels_del:
        with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
            futs = [pool.submit(delete_release, repo, r) for r in rels_del]
            for fut in concurrent.futures.as_completed(futs):
                fut.result()

    if tags_del:
        delete_remote_tags(args.remote, tags_del)

    print(f"Deleted {len(rels_del)} release(s) and {len(tags_del)} remote tag(s).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
