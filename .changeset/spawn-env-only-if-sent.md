---
default: minor
---

process.spawn now takes a non-empty envOnlyIfSent list for a start of Claude Code alone, also without launcherSuppliesCli, as 13047a51 does. server.capabilities lists process.spawn.env_only_if_sent, and starts with a list are measured on Linux, and on macOS for a launcher.
