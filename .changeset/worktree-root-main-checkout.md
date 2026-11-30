---
default: patch
---

On Linux and macOS git.worktree_remove now refuses a worktreeRoot that is or is in the main checkout of a linked baseRepo, when that checkout has a real `.git` folder, and a `<directory>` level that is or holds that checkout or a bare `R.git`, as 87375cc7 does. Before, it could delete a worktree there with its uncommitted files.
