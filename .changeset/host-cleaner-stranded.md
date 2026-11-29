---
default: minor
---

On Linux the host cleaner now ends a stranded daemon with one SIGKILL, and each process left in its group with SIGTERM, as build 13047a51 does.
