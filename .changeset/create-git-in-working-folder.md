---
default: patch
---

On Windows git.worktree_create now answers git_not_found for a git only in the daemon's working folder that no absolute PATH entry names, as 87375cc7 and 13047a51 do.
