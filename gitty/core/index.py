import os
import struct
import hashlib


class IndexEntry:
    def __init__(
        self,
        ctime_s,
        ctime_ns,
        mtime_s,
        mtime_ns,
        dev,
        ino,
        mode,
        uid,
        gid,
        fsize,
        hash_val,
        flags,
        path,
    ):
        self.ctime_s = ctime_s
        self.ctime_ns = ctime_ns
        self.mtime_s = mtime_s
        self.mtime_ns = mtime_ns
        self.dev = dev
        self.ino = ino
        self.mode = mode
        self.uid = uid
        self.gid = gid
        self.fsize = fsize
        self.hash_val = hash_val  # bytes (20)
        self.flags = flags
        self.path = path


class Index:
    def __init__(self, entries=None):
        self.entries = entries or []

    def add_entry(self, entry):
        for i, e in enumerate(self.entries):
            if e.path == entry.path:
                self.entries[i] = entry
                return
        self.entries.append(entry)


def read_index(repo_root):
    index_path = os.path.join(repo_root, ".gitty", "index")
    if not os.path.exists(index_path):
        return Index()

    with open(index_path, "rb") as f:
        file_data = f.read()

    if len(file_data) < 32:
        raise Exception("index file is too short")

    content = file_data[:-20]
    expected_checksum = file_data[-20:]

    actual_checksum = hashlib.sha1(content).digest()
    if expected_checksum != actual_checksum:
        raise Exception("index file checksum mismatch (corrupted)")

    # Read Header
    signature = content[:4]
    if signature != b"DIRC":
        raise Exception("invalid index signature")

    version = struct.unpack(">I", content[4:8])[0]
    if version != 2:
        raise Exception(f"unsupported index version {version}")

    num_entries = struct.unpack(">I", content[8:12])[0]

    entries = []
    offset = 12
    for _ in range(num_entries):
        start_pos = offset
        ctime_s, ctime_ns, mtime_s, mtime_ns, dev, ino, mode, uid, gid, fsize = (
            struct.unpack(">10I", content[offset : offset + 40])
        )
        offset += 40
        hash_val = content[offset : offset + 20]
        offset += 20
        flags = struct.unpack(">H", content[offset : offset + 2])[0]
        offset += 2

        path_len = flags & 0xFFF

        null_idx = content.find(b"\x00", offset)
        path = content[offset:null_idx].decode("utf-8")
        offset = null_idx + 1

        entry_size = offset - start_pos
        padding_length = (8 - (entry_size % 8)) % 8
        offset += padding_length

        entries.append(
            IndexEntry(
                ctime_s,
                ctime_ns,
                mtime_s,
                mtime_ns,
                dev,
                ino,
                mode,
                uid,
                gid,
                fsize,
                hash_val,
                flags,
                path,
            )
        )

    return Index(entries)


def write_index(repo_root, index: Index):
    index.entries.sort(key=lambda x: x.path)

    content = bytearray()
    content.extend(b"DIRC")
    content.extend(struct.pack(">I", 2))
    content.extend(struct.pack(">I", len(index.entries)))

    for entry in index.entries:
        start_pos = len(content)

        content.extend(
            struct.pack(
                ">10I",
                entry.ctime_s,
                entry.ctime_ns,
                entry.mtime_s,
                entry.mtime_ns,
                entry.dev,
                entry.ino,
                entry.mode,
                entry.uid,
                entry.gid,
                entry.fsize,
            )
        )
        content.extend(entry.hash_val)
        content.extend(struct.pack(">H", entry.flags))
        content.extend(entry.path.encode("utf-8"))
        content.append(0)

        entry_size = len(content) - start_pos
        padding_length = (8 - (entry_size % 8)) % 8
        content.extend(b"\x00" * padding_length)

    checksum = hashlib.sha1(content).digest()
    content.extend(checksum)

    index_path = os.path.join(repo_root, ".gitty", "index")
    with open(index_path, "wb") as f:
        f.write(content)
