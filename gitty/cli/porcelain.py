import os
import time
import binascii
from pathlib import Path

import click
from gitty.core.hash import hash_object
from gitty.core.stat import get_file_stats
from gitty.core.commit import create_commit
from gitty.core.utils import find_gitty_root
from gitty.core.repository import init_gitty
from gitty.core.object import read_object, resolve_ref
from gitty.core.config import read_config, write_config
from gitty.core.index import read_index, write_index, IndexEntry
from gitty.core.tree import build_tree, write_tree_object, parse_tree


@click.command()
def init_cmd():
    try:
        msg = init_gitty()
        click.echo(msg)
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.argument("paths", nargs=-1, required=True)
def add_cmd(paths):
    try:
        repo_root = find_gitty_root()
        index = read_index(repo_root)
        abs_root = os.path.abspath(repo_root)

        for path_arg in paths:
            if not os.path.exists(path_arg):
                click.echo(f"Error: {path_arg} does not exist", err=True)
                continue

            if os.path.isfile(path_arg):
                files_to_add = [path_arg]
            else:
                files_to_add = []
                for root, dirs, files in os.walk(path_arg):
                    if ".gitty" in dirs:
                        dirs.remove(".gitty")
                    for f in files:
                        files_to_add.append(os.path.join(root, f))

            for file_path in files_to_add:
                abs_path = os.path.abspath(file_path)
                rel_path = os.path.relpath(abs_path, abs_root).replace("\\", "/")

                if rel_path.startswith(".gitty/"):
                    continue

                hash_str = hash_object(abs_path)
                hash_bytes = binascii.unhexlify(hash_str)

                st = os.stat(abs_path)
                git_mode = 0o100755 if (st.st_mode & 0o111) else 0o100644

                dev, ino, uid, gid = get_file_stats(abs_path)
                mtime = int(st.st_mtime)
                mtime_ns = int((st.st_mtime - mtime) * 1e9)

                path_len = min(len(rel_path), 0xFFF)

                entry = IndexEntry(
                    ctime_s=mtime,
                    ctime_ns=mtime_ns,
                    mtime_s=mtime,
                    mtime_ns=mtime_ns,
                    dev=dev,
                    ino=ino,
                    mode=git_mode,
                    uid=uid,
                    gid=gid,
                    fsize=st.st_size,
                    hash_val=hash_bytes,
                    flags=path_len,
                    path=rel_path,
                )
                index.add_entry(entry)

        write_index(repo_root, index)
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.option("-m", "--message", required=True, help="commit message")
def commit_cmd(message):
    try:
        repo_root = find_gitty_root()
        config = read_config(repo_root)

        user_name = config.get("user.name")
        user_email = config.get("user.email")
        if not user_name or not user_email:
            click.echo(
                "Error: user.name and user.email must be set in config.", err=True
            )
            return

        index = read_index(repo_root)
        root_node = build_tree(index)
        tree_hash_bytes = write_tree_object(root_node)
        tree_hash = tree_hash_bytes.hex()

        parent_hash = ""
        try:
            head_hash = resolve_ref(repo_root, "HEAD")
            if len(head_hash) == 40:
                parent_hash = head_hash
        except:
            pass

        commit_hash = create_commit(
            tree_hash, parent_hash, message, user_name, user_email
        )

        head_path = os.path.join(repo_root, ".gitty", "HEAD")
        with open(head_path, "r") as f:
            head_content = f.read().strip()

        if head_content.startswith("ref: "):
            branch_path = head_content[5:]
            full_branch_path = os.path.join(repo_root, ".gitty", branch_path)
            os.makedirs(os.path.dirname(full_branch_path), exist_ok=True)
            with open(full_branch_path, "w") as f:
                f.write(commit_hash + "\n")
        else:
            with open(head_path, "w") as f:
                f.write(commit_hash + "\n")

        click.echo(f"[{commit_hash[:7]}] {message}")
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.argument("name", required=False)
def branch_cmd(name):
    try:
        repo_root = find_gitty_root()
        head_path = os.path.join(repo_root, ".gitty", "HEAD")
        current_branch = ""
        if os.path.exists(head_path):
            with open(head_path, "r") as f:
                head_content = f.read().strip()
                if head_content.startswith("ref: refs/heads/"):
                    current_branch = head_content[16:]

        if not name:
            heads_dir = os.path.join(repo_root, ".gitty", "refs", "heads")
            if not os.path.exists(heads_dir):
                return
            for entry in os.listdir(heads_dir):
                if os.path.isdir(os.path.join(heads_dir, entry)):
                    continue
                if entry == current_branch:
                    click.echo(f"* \033[32m{entry}\033[0m")
                else:
                    click.echo(f"  {entry}")
            return

        if ".." in name:
            click.echo("Invalid branch name", err=True)
            return

        try:
            commit_hash = resolve_ref(repo_root, "HEAD")
        except:
            click.echo("Error: Not a valid object name: 'HEAD'", err=True)
            return

        new_branch_path = os.path.join(repo_root, ".gitty", "refs", "heads", name)
        if os.path.exists(new_branch_path):
            click.echo(f"Error: A branch named '{name}' already exists.", err=True)
            return

        os.makedirs(os.path.dirname(new_branch_path), exist_ok=True)
        with open(new_branch_path, "w") as f:
            f.write(commit_hash + "\n")

    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.argument("key")
@click.argument("value", required=False)
def config_cmd(key, value):
    try:
        repo_root = find_gitty_root()
        config = read_config(repo_root)
        if value is None:
            if key in config:
                click.echo(config[key])
        else:
            config[key] = value
            write_config(repo_root, config)
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


def clean_working_tree(repo_root):
    for entry in os.listdir(repo_root):
        if entry == ".gitty":
            continue
        path = os.path.join(repo_root, entry)
        if os.path.isdir(path):
            import shutil

            shutil.rmtree(path)
        else:
            os.remove(path)


def restore_tree(repo_root, tree_hash, target_dir, index):
    obj_type, data = read_object(tree_hash)
    if obj_type != "tree":
        raise Exception(f"expected tree object, got {obj_type}")

    entries = parse_tree(data)
    os.makedirs(target_dir, exist_ok=True)

    for entry in entries:
        path = os.path.join(target_dir, entry.name)
        if entry.mode in ("40000", "040000"):
            restore_tree(repo_root, entry.hash_val, path, index)
        else:
            blob_type, blob_data = read_object(entry.hash_val)
            if blob_type != "blob":
                raise Exception(f"expected blob object, got {blob_type}")

            with open(path, "wb") as f:
                f.write(blob_data)

            if entry.mode == "100755":
                os.chmod(path, 0o755)

            st = os.stat(path)
            abs_root = os.path.abspath(repo_root)
            abs_path = os.path.abspath(path)
            rel_path = os.path.relpath(abs_path, abs_root).replace("\\", "/")

            dev, ino, uid, gid = get_file_stats(abs_path)
            hash_bytes = binascii.unhexlify(entry.hash_val)

            git_mode = 0o100755 if entry.mode == "100755" else 0o100644
            mtime = int(st.st_mtime)
            mtime_ns = int((st.st_mtime - mtime) * 1e9)

            idx_entry = IndexEntry(
                ctime_s=mtime,
                ctime_ns=mtime_ns,
                mtime_s=mtime,
                mtime_ns=mtime_ns,
                dev=dev,
                ino=ino,
                mode=git_mode,
                uid=uid,
                gid=gid,
                fsize=st.st_size,
                hash_val=hash_bytes,
                flags=(len(rel_path) & 0xFFF),
                path=rel_path,
            )
            index.add_entry(idx_entry)


@click.command()
@click.argument("target")
def checkout_cmd(target):
    try:
        repo_root = find_gitty_root()
        commit_hash = resolve_ref(repo_root, target)

        obj_type, commit_data = read_object(commit_hash)
        if obj_type != "commit":
            click.echo("Target is not a commit", err=True)
            return

        tree_hash = ""
        lines = commit_data.decode("utf-8").split("\n")
        for line in lines:
            if line.startswith("tree "):
                tree_hash = line[5:].strip()
                break

        if not tree_hash:
            click.echo("Could not find tree hash in commit", err=True)
            return

        click.echo("Cleaning working directory...")
        clean_working_tree(repo_root)

        from gitty.core.index import Index

        index = Index()

        click.echo(f"Restoring files from tree {tree_hash}...")
        restore_tree(repo_root, tree_hash, repo_root, index)

        write_index(repo_root, index)

        head_path = os.path.join(repo_root, ".gitty", "HEAD")
        target_branch_path = os.path.join(repo_root, ".gitty", "refs", "heads", target)

        if os.path.exists(target_branch_path):
            head_content = f"ref: refs/heads/{target}\n"
        else:
            head_content = f"{commit_hash}\n"

        with open(head_path, "w") as f:
            f.write(head_content)

        click.echo(f"Successfully checked out {target}")
    except Exception as e:
        click.echo(f"Error: {e}", err=True)


@click.command()
@click.argument("hash_val", required=False, default="HEAD")
def log_cmd(hash_val):
    try:
        repo_root = find_gitty_root()
        current_hash = resolve_ref(repo_root, hash_val)

        while current_hash:
            obj_type, data = read_object(current_hash)
            if obj_type != "commit":
                click.echo("Error: object is not a commit", err=True)
                return

            lines = data.decode("utf-8").split("\n")
            author = ""
            date_str = ""
            message = ""
            parent_hash = ""

            in_message = False
            for line in lines:
                if in_message:
                    message += line + "\n"
                    continue

                if line == "":
                    in_message = True
                    continue

                if line.startswith("parent "):
                    parent_hash = line[7:].strip()
                elif line.startswith("author "):
                    author_parts = line[7:].split(">", 1)
                    if len(author_parts) == 2:
                        author = author_parts[0] + ">"
                        date_info = author_parts[1].strip()
                        fields = date_info.split()
                        if len(fields) == 2:
                            import datetime

                            t = datetime.datetime.fromtimestamp(int(fields[0]))
                            date_str = (
                                t.strftime("%a %b %d %H:%M:%S %Y") + " " + fields[1]
                            )
                        else:
                            date_str = date_info

            click.echo(f"\033[33mcommit {current_hash}\033[0m")
            click.echo(f"Author: {author}")
            click.echo(f"Date:   {date_str}\n")

            for ml in message.strip().split("\n"):
                click.echo(f"    {ml}")
            click.echo("")

            current_hash = parent_hash
    except Exception as e:
        click.echo(f"Error: {e}", err=True)
