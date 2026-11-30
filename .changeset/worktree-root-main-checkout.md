---
default: patch
---

On Linux and macOS git.worktree_remove now refuses a worktreeRoot that is or is in the main checkout of a linked baseRepo, and a `<directory>` level that is or holds it, as 87375cc7 does. Before, it could delete a worktree there with its uncommitted files.
