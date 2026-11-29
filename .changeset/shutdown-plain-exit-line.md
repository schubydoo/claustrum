---
default: patch
---

On Linux a child that a shutdown ends by the group SIGKILL alone now logs no exit line, as most runs of 87375cc7 and 13047a51 do.
