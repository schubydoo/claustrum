---
default: patch
---

On Windows the git methods now skip a git in the daemon's working folder that no absolute PATH entry names, as builds 87375cc7 and 13047a51 do. They run the git of a PATH folder, or answer as with no git.
