---
default: minor
---

On Windows, git.worktree_create now refuses a repository before git runs when the daemon token holds Administrators for deny only, as build 13047a51 does.
