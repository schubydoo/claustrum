---
default: patch
---

In shadow mode git.worktree_create now answers the unusable `.git` text, not not_a_repo, when its repository test exits 128 in a baseRepo with its own `.git` folder, as 87375cc7 does on macOS.
