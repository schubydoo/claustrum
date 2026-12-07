---
default: patch
---

In shadow mode a git call now makes the settings copy folder again when it went from the disk while the daemon ran, except for the call right after a listing, as 87375cc7 does on macOS.
