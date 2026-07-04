# Gitty 🚀

**Gitty** is a lightweight, educational implementation of the Git version control system, written from scratch in Go. 

The goal of this project is to demystify how Git works under the hood by rebuilding its core data structures, object database, and command-line interfaces from the ground up, starting from the low-level "plumbing" commands up to the high-level user-facing "porcelain" commands.

## Architecture & Design
- **CLI Framework:** Built using [Cobra](https://github.com/spf13/cobra) to handle subcommands and flags.
- **Database (`.gitty/objects`):** Implements a content-addressable file system. Every file (blob), directory (tree), and commit is hashed using SHA-1 and compressed using zlib before being written to disk.
- **Staging Area (`.gitty/index`):** Implements a custom binary parser to serialize and deserialize the Git index. It securely tracks file metadata (inode, dev, permissions, timestamps), uses 8-byte null padding, and enforces a SHA-1 checksum footer for integrity.
- **Cross-Platform:** Includes OS-specific implementations (`stat_windows.go` and `stat_unix.go`) to accurately read file metadata across both Windows and Unix systems.

## Current Progress & Commands

We have successfully built a full end-to-end version control lifecycle. You can initialize a repo, stage files, create branches, make commits, view the log, and time-travel through history!

### 🔧 The "Plumbing" (Low-Level Commands)
These commands interact directly with the `.gitty` database and objects.
*   `gitty hash-object [-w] <file>`: Computes the SHA-1 hash of a file and optionally writes it to the database.
*   `gitty cat-file [-p|-t|-s] <hash>`: Decompresses and displays the contents, type, or size of a raw object.
*   `gitty write-tree`: Snapshots the staging area into a recursive `tree` object representing the directory structure.
*   `gitty commit-tree <tree-hash> -m <msg> [-p <parent-hash>]`: Wraps a tree into a commit object containing author details and a timestamp.
*   `gitty update-ref <ref> <hash>`: Safely updates a branch file to point to a specific commit hash.

### 🚽 The "Porcelain" (High-Level Commands)
These commands automate the plumbing to provide a smooth, user-friendly workflow.
*   `gitty init`: Initializes an empty `.gitty` repository with the standard `objects`, `refs`, and `HEAD` structures.
*   `gitty config <key> [value]`: Sets or gets repository configuration (e.g. `user.name`, `user.email`).
*   `gitty add <files...>`: Hashes files and stages their metadata into the binary `.gitty/index`.
*   `gitty branch [name]`: Lists existing branches or creates a new branch pointer.
*   `gitty commit -m <msg>`: Automates the entire commit pipeline (`write-tree` -> `commit-tree` -> `update-ref`).
*   `gitty log [hash]`: Walks backward through the commit history and prints a formatted, colorized log.
*   `gitty checkout <branch-or-hash>`: Forcefully updates the working directory to match a specific commit, rebuilds the index, and updates `HEAD`.

## Getting Started

1. **Build the binary:**
   ```bash
   go build -o gitty.exe
   ```
2. **Initialize a repo and configure:**
   ```bash
   ./gitty init
   ./gitty config user.name "Your Name"
   ./gitty config user.email "you@example.com"
   ```
3. **Stage and Commit:**
   ```bash
   ./gitty add main.go
   ./gitty commit -m "Initial commit"
   ```
4. **Branch and Time Travel:**
   ```bash
   ./gitty branch feature-1
   ./gitty checkout feature-1
   ./gitty log
   ```
