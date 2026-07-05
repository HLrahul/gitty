import os
import re


def find_gitty_root():
    dir_path = os.getcwd()
    while True:
        gitty_path = os.path.join(dir_path, ".gitty")
        if os.path.isdir(gitty_path):
            return dir_path

        parent = os.path.dirname(dir_path)
        if parent == dir_path:
            raise Exception(
                "not a gitty repository (or any of the parent directories): .gitty"
            )
        dir_path = parent


hash_regex = re.compile(r"^[0-9a-f]{4,}$")


def validate_hash(hash_val):
    if not hash_regex.match(hash_val):
        raise ValueError(
            "invalid hash format: must be at least 4 lowercase hex characters"
        )
