import os


def init_gitty():
    if os.path.exists(".gitty"):
        raise Exception("a gitty repo already exists in this directory")

    os.makedirs(".gitty/objects", exist_ok=True)
    os.makedirs(".gitty/refs/heads", exist_ok=True)

    with open(".gitty/HEAD", "w") as f:
        f.write("ref: refs/heads/main")

    return f"Initialized an empty gitty repository in {os.getcwd()}/.gitty"
