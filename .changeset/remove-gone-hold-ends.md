---
default: patch
---

This is git.worktree_remove on Windows, for a gone worktree with no .claude folder. A plain folder above baseRepo can move to a second repository right after the first rev-parse --show-toplevel call of the remove. The remove then mostly keeps the branch of the same name there and answers "branchKept":true, as 13047a51 does. In the other runs that branch goes. On 13047a51 a few runs answer an error instead.
