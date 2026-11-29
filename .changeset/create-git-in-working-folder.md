---
default: patch
---

On Windows git.worktree_create now answers git_not_found when only the daemon's working folder holds a git, as builds 87375cc7 and 13047a51 do.
