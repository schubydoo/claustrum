---
default: patch
---

On Windows git.worktree_remove of a gone worktree with no .claude folder, whose folder above baseRepo moves to a second repository mostly keeps that repository's branch of the same name and answers "branchKept":true, as 13047a51 does. In the other runs that branch goes, as on 13047a51.
