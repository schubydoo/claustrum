---
default: patch
---

In shadow mode a settings copy folder removed from the disk right after a listing is there again at the end of a request that succeeds, as on 87375cc7 (macOS). The build of the next git call makes a gone folder again, except for the call right after a listing (claustrum's own).
