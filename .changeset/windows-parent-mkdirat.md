---
default: patch
---

On Windows a denied .claude folder of git.worktree_create now reads mkdirat with the folder name, as build 13047a51 gives it.
