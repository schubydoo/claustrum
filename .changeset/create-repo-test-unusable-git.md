---
default: patch
---

git.worktree_create now answers the unusable `.git` text, not not_a_repo, when its repository test exits with an error in a repository with a `.git` folder, as 87375cc7 does on macOS.
