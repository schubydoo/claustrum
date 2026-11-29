---
default: minor
---

On Linux the host cleaner now ends with one SIGKILL a stranded daemon whose socket folder is gone and that holds no run-dir lock, and ends each process left in its group with SIGTERM, as build 13047a51 does.
