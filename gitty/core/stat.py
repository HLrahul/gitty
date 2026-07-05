import os


def get_file_stats(path):
    st = os.stat(path)
    # Using 32-bit representations
    dev = int(st.st_dev) & 0xFFFFFFFF
    ino = int(st.st_ino) & 0xFFFFFFFF
    uid = int(st.st_uid) & 0xFFFFFFFF
    gid = int(st.st_gid) & 0xFFFFFFFF
    return dev, ino, uid, gid
