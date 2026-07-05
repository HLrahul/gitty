import os
import sys

import click

from gitty.core.index import read_index
from gitty.core.object import read_object
from gitty.core.commit import create_commit
from gitty.core.utils import find_gitty_root
from gitty.core.hash import hash_object, write_object
from gitty.core.tree import build_tree, write_tree_object


@click.command()
@click.option(
    "-w", "--write", is_flag=True, help="Write the object into the object database"
)
@click.argument("file_path", required=True)
def hash_object_cmd(write, file_path):
    if write:
        hash_val = hash_object(file_path)
    else:
        with open(file_path, "rb") as f:
            data = f.read()
        import hashlib

        content = f"blob {len(data)}\x00".encode("utf-8") + data
        hash_val = hashlib.sha1(content).hexdigest()
    click.echo(hash_val)


@click.command()
@click.option("-p", "mode", flag_value="p", help="Pretty-print the contents")
@click.option("-t", "mode", flag_value="t", help="Show object type")
@click.option("-s", "mode", flag_value="s", help="Show object size")
@click.argument("hash_val", required=True)
def cat_file_cmd(mode, hash_val):
    try:
        obj_type, data = read_object(hash_val)
    except Exception as e:
        click.echo(f"Error: {e}", err=True)
        return

    if mode == "t":
        click.echo(obj_type)
    elif mode == "s":
        click.echo(len(data))
    elif mode == "p":
        # sys.stdout.buffer to write raw bytes
        sys.stdout.buffer.write(data)
    else:
        click.echo("Error: must specify -p, -t, or -s", err=True)


@click.command()
def write_tree_cmd():
    try:
        repo_root = find_gitty_root()
        index = read_index(repo_root)
        root_node = build_tree(index)
        tree_hash = write_tree_object(root_node)
        click.echo(tree_hash.hex())
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.option("-m", "--message", required=True, help="Commit message")
@click.option("-p", "--parent", help="Parent commit hash")
@click.argument("tree_hash", required=True)
def commit_tree_cmd(message, parent, tree_hash):
    try:
        repo_root = find_gitty_root()
        from gitty.core.config import read_config

        config = read_config(repo_root)
        user_name = config.get("user.name", "Unknown")
        user_email = config.get("user.email", "unknown@example.com")

        commit_hash = create_commit(tree_hash, parent, message, user_name, user_email)
        click.echo(commit_hash)
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.argument("ref", required=True)
@click.argument("hash_val", required=True)
def update_ref_cmd(ref, hash_val):
    try:
        repo_root = find_gitty_root()
        ref_path = os.path.join(repo_root, ".gitty", ref)
        if not ref_path.startswith(os.path.join(repo_root, ".gitty", "refs")):
            ref_path = os.path.join(repo_root, ".gitty", "refs", "heads", ref)

        os.makedirs(os.path.dirname(ref_path), exist_ok=True)
        with open(ref_path, "w") as f:
            f.write(hash_val + "\n")
    except Exception as e:
        click.echo(f"Error: {e}", err=True)
