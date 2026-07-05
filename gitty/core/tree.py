import binascii

from .hash import write_object


class TreeEntry:
    def __init__(self, mode, name, hash_val):
        self.mode = mode
        self.name = name
        self.hash_val = hash_val  # string hex


def parse_tree(data):
    entries = []
    offset = 0
    while offset < len(data):
        null_idx = data.find(b"\x00", offset)
        if null_idx == -1:
            raise Exception("invalid tree entry format")

        mode_and_name = data[offset:null_idx].decode("utf-8")
        parts = mode_and_name.split(" ", 1)
        if len(parts) != 2:
            raise Exception("invalid tree entry format")

        offset = null_idx + 1
        hash_bytes = data[offset : offset + 20]
        offset += 20

        entries.append(TreeEntry(parts[0], parts[1], hash_bytes.hex()))

    return entries


class TreeNode:
    def __init__(self, mode="", name="", hash_val=b""):
        self.mode = mode
        self.name = name
        self.hash_val = hash_val
        self.children = {}  # name -> TreeNode


def build_tree(index):
    root = TreeNode()
    for entry in index.entries:
        parts = entry.path.split("/")
        curr = root
        for i, part in enumerate(parts):
            if i == len(parts) - 1:
                curr.children[part] = TreeNode(
                    mode=oct(entry.mode)[2:], name=part, hash_val=entry.hash_val
                )
            else:
                if part not in curr.children:
                    curr.children[part] = TreeNode(mode="40000", name=part, children={})
                curr = curr.children[part]
    return root


def write_tree_object(node):
    if not node.children:
        return node.hash_val

    children = list(node.children.values())

    # Sort children: directories have '/' appended
    def sort_key(c):
        return c.name + ("/" if c.children else "")

    children.sort(key=sort_key)

    content = bytearray()
    for child in children:
        child_hash = write_tree_object(child)
        child.hash_val = child_hash

        content.extend(f"{child.mode} {child.name}\x00".encode("utf-8"))
        content.extend(child.hash_val)

    hash_str = write_object("tree", bytes(content))
    return binascii.unhexlify(hash_str)
