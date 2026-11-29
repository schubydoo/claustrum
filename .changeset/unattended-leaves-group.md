---
default: minor
---

On Linux and macOS the unattended end sends no group SIGKILL after a child that left at its SIGTERM, as 13047a51 does. A Claude Code child still gets its own group end, and server.capabilities lists `process.spawn.unattended_leaves_group`.
