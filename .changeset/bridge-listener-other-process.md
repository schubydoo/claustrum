---
default: patch
---

On Linux the listener check of the bridge now refuses a listener of the own user that is no daemon for the socket. It exits 79 with the kind other_process, as build 13047a51 does.
