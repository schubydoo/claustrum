---
default: patch
---

On Linux a child that a shutdown ends by the group SIGKILL alone now logs no exit line, as 87375cc7 and 13047a51 do.
