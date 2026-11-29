---
default: patch
---

On Linux a stream-json child that ignores the shutdown SIGTERM and dies by the group SIGKILL now logs no exit line, as most runs of 87375cc7 and 13047a51 do.
