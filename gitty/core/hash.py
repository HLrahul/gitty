import os
import zlib
import hashlib

from .utils import find_gitty_root


def write_object(obj_type, data):
    if isinstance(data, str):
        data = data.encode("utf-8")
    content = f"{obj_type} {len(data)}\x00".encode("utf-8") + data

    hash_val = hashlib.sha1(content).hexdigest()

    compressed = zlib.compress(content)

    folder_name = hash_val[:2]
    object_name = hash_val[2:]

    repo_root = find_gitty_root()
    object_path = os.path.join(repo_root, ".gitty", "objects", folder_name)
    os.makedirs(object_path, exist_ok=True)

    file_path = os.path.join(object_path, object_name)
    with open(file_path, "wb") as f:
        f.write(compressed)

    return hash_val


def hash_object(file_name):
    if not file_name:
        raise ValueError("No file name provided")
    with open(file_name, "rb") as f:
        file_data = f.read()
    return write_object("blob", file_data)
