import time
from .hash import write_object


def create_commit(tree_hash, parent_hash, msg, user_name, user_email):
    timestamp = int(time.time())
    offset = -time.timezone if (time.localtime().tm_isdst == 0) else -time.altzone

    sign = "+" if offset >= 0 else "-"
    offset = abs(offset)
    hours = offset // 3600
    minutes = (offset % 3600) // 60
    tz = f"{sign}{hours:02d}{minutes:02d}"

    author_line = f"{user_name} <{user_email}> {timestamp} {tz}"

    content = []
    content.append(f"tree {tree_hash}")
    if parent_hash:
        content.append(f"parent {parent_hash}")

    content.append(f"author {author_line}")
    content.append(f"committer {author_line}")
    content.append("")
    content.append(msg)
    content.append("")

    return write_object("commit", "\n".join(content))
