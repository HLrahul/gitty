import os
import zlib

from .utils import find_gitty_root, validate_hash, hash_regex


def read_object(hash_val):
    validate_hash(hash_val)
    repo_root = find_gitty_root()

    folder = hash_val[:2]
    filename = hash_val[2:]
    path = os.path.join(repo_root, ".gitty", "objects", folder, filename)

    with open(path, "rb") as f:
        compressed = f.read()

    decompressed = zlib.decompress(compressed)

    null_idx = decompressed.find(b"\x00")
    if null_idx == -1:
        raise Exception("invalid object format: no null byte found")

    header = decompressed[:null_idx].decode("utf-8")
    parts = header.split(" ")
    if len(parts) != 2:
        raise Exception("invalid object header format")

    obj_type = parts[0]
    data = decompressed[null_idx + 1 :]
    return obj_type, data


def resolve_ref(repo_root, ref):
    if len(ref) == 40 and hash_regex.match(ref):
        return ref

    ref_path = os.path.join(repo_root, ".gitty", ref)
    if not os.path.exists(ref_path):
        ref_path = os.path.join(repo_root, ".gitty", "refs", "heads", ref)
        if not os.path.exists(ref_path):
            raise Exception(f"failed to resolve ref {ref}")

    with open(ref_path, "r") as f:
        content = f.read().strip()

    if content.startswith("ref: "):
        target_ref = content[5:].strip()
        return resolve_ref(repo_root, target_ref)

    return content
