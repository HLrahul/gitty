# Gitty 🚀

**Gitty** is a lightweight, educational implementation of the Git version control system, written from scratch in Python. 

The goal of this project is to demystify how Git works under the hood by rebuilding its core data structures, object database, and command-line interfaces from the ground up, starting from the low-level "plumbing" commands up to the high-level user-facing "porcelain" commands.

## Architecture & Design
- **CLI Framework:** Built using [Click](https://click.palletsprojects.com/) to handle subcommands and flags.
- **Database (`.gitty/objects`):** Implements a content-addressable file system. Every file (blob), directory (tree), and commit is hashed using SHA-1 and compressed using zlib before being written to disk.
- **Staging Area (`.gitty/index`):** Implements a custom binary parser to serialize and deserialize the Git index using the `struct` module. It securely tracks file metadata (inode, dev, permissions, timestamps), uses 8-byte null padding, and enforces a SHA-1 checksum footer for integrity.
- **Cross-Platform:** Uses `os.stat` to accurately read file metadata across different operating systems.

## Project Structure

```text
gitty/
├── gitty/
│   ├── cli/                    # CLI Layer using Click
│   │   ├── __init__.py
│   │   ├── cli.py              # Root CLI group
│   │   ├── plumbing.py         # Low-level commands
│   │   └── porcelain.py        # High-level commands
│   └── core/                   # Core Git logic
│       ├── __init__.py
│       ├── commit.py           # Commit object creation
│       ├── config.py           # .gitty/config parser
│       ├── hash.py             # SHA-1 hashing & zlib compression
│       ├── index.py            # .gitty/index binary parser
│       ├── object.py           # Object database reader
│       ├── repository.py       # Repo initialization
│       ├── stat.py             # File metadata extraction
│       ├── tree.py             # Tree object generation
│       └── utils.py            # Helpers
├── main.py                     # Entry point
├── requirements.txt            # Dependencies
└── README.md
```

## Current Progress & Commands

We have successfully built a full end-to-end version control lifecycle. You can initialize a repo, stage files, create branches, make commits, view the log, and time-travel through history!

### 🔧 The "Plumbing" (Low-Level Commands)
These commands interact directly with the `.gitty` database and objects.
*   `python main.py hash-object [-w] <file>`: Computes the SHA-1 hash of a file and optionally writes it to the database.
*   `python main.py cat-file [-p|-t|-s] <hash>`: Decompresses and displays the contents, type, or size of a raw object.
*   `python main.py write-tree`: Snapshots the staging area into a recursive `tree` object representing the directory structure.
*   `python main.py commit-tree <tree-hash> -m <msg> [-p <parent-hash>]`: Wraps a tree into a commit object containing author details and a timestamp.
*   `python main.py update-ref <ref> <hash>`: Safely updates a branch file to point to a specific commit hash.

### 🚽 The "Porcelain" (High-Level Commands)
These commands automate the plumbing to provide a smooth, user-friendly workflow.
*   `python main.py init`: Initializes an empty `.gitty` repository with the standard `objects`, `refs`, and `HEAD` structures.
*   `python main.py config <key> [value]`: Sets or gets repository configuration (e.g. `user.name`, `user.email`).
*   `python main.py add <files...>`: Hashes files and stages their metadata into the binary `.gitty/index`.
*   `python main.py branch [name]`: Lists existing branches or creates a new branch pointer.
*   `python main.py commit -m <msg>`: Automates the entire commit pipeline (`write-tree` -> `commit-tree` -> `update-ref`).
*   `python main.py log [hash]`: Walks backward through the commit history and prints a formatted, colorized log.
*   `python main.py checkout <branch-or-hash>`: Forcefully updates the working directory to match a specific commit, rebuilds the index, and updates `HEAD`.

## Getting Started

1. **Setup the environment:**
   ```bash
   python -m venv .venv
   # On Windows:
   .\.venv\Scripts\Activate.ps1
   # On Unix/macOS:
   # source .venv/bin/activate
   pip install -r requirements.txt
   ```
2. **Initialize a repo and configure:**
   ```bash
   python main.py init
   python main.py config user.name "Your Name"
   python main.py config user.email "you@example.com"
   ```
3. **Stage and Commit:**
   ```bash
   python main.py add main.py
   python main.py commit -m "Initial commit"
   ```
4. **Branch and Time Travel:**
   ```bash
   python main.py branch feature-1
   python main.py checkout feature-1
   python main.py log
   ```
