---
default: patch
---

On Linux the place check now makes the stat, statfs, open and handle calls of build 13047a51 on each folder of the walk, so a slow FUSE mount reaches the 8 s limit as there, and a check past that limit exits without a wait for its walk.
