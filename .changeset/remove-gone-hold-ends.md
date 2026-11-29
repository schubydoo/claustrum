---
default: patch
---

On Windows, when a folder above baseRepo moves to a second repository during git.worktree_remove of a gone worktree with no .claude folder, the remove mostly keeps the branch of the same name in that repository and answers "branchKept":true, as 13047a51 does. In the other runs that branch goes, as on 13047a51.
