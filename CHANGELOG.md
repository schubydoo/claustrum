# Changelog

All notable changes to claustrum are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/), and this project adheres to
[Semantic Versioning](https://semver.org/).

## 1.23.2 (2026-12-12)

[Compare with 1.23.1](https://github.com/schubydoo/claustrum/compare/v1.23.1...v1.23.2)

### Fixes

- In shadow mode git.worktree_create now answers the unusable `.git` text, not not_a_repo, when its repository test exits 128 in a baseRepo with its own `.git` folder, as 87375cc7 does on macOS. ([#1447](https://github.com/schubydoo/claustrum/pull/1447))
- In shadow mode a settings copy folder removed from the disk right after a listing is there again at the end of a request that succeeds, as on 87375cc7 (macOS). Claustrum's own: the build of a later git call makes a gone folder again, with no remake between a listing and its call. ([#1447](https://github.com/schubydoo/claustrum/pull/1447))

## 1.23.1 (2026-11-30)

[Compare with 1.23.0](https://github.com/schubydoo/claustrum/compare/v1.23.0...v1.23.1)

### Fixes

- On Linux and macOS git.worktree_remove now refuses a worktreeRoot that is or is in the main checkout of a linked baseRepo, when that checkout has a real `.git` folder, and a `<directory>` level that is or holds that checkout or a bare `R.git`, as 87375cc7 does. Before, it could delete a worktree there with its uncommitted files. ([#1422](https://github.com/schubydoo/claustrum/pull/1422))

## 1.23.0 (2026-11-30)

[Compare with 1.22.0](https://github.com/schubydoo/claustrum/compare/v1.22.0...v1.23.0)

### Features

- The bridge now checks the listener when CLAUDE_SSH_LISTENER_CHECK is set to a value other than 0 or empty, and it exits 79 when it refuses the listener, as build 13047a51 does. ([#1380](https://github.com/schubydoo/claustrum/pull/1380))
- On Linux and macOS server.capabilities now lists git.worktree_create.another_account_code after process.spawn.link_bound, as 13047a51 does. ([#1371](https://github.com/schubydoo/claustrum/pull/1371))
- On Linux and macOS the daemon now ends what an exited Claude Code child leaves in its process group and lists `process.cli_exit_ends_group`, as 13047a51 does, unless CLAUDE_SSH_LEAVE_GROUPS is 1. ([#1375](https://github.com/schubydoo/claustrum/pull/1375))
- On Windows, git.worktree_create now refuses a repository before git runs when the daemon token holds Administrators for deny only, as build 13047a51 does. ([#1386](https://github.com/schubydoo/claustrum/pull/1386))
- On Linux server.capabilities now shows endedInstances, at most 8 good entries of an old retired.json in the socket folder, as build 13047a51 does. ([#1383](https://github.com/schubydoo/claustrum/pull/1383))
- On Linux the host cleaner now runs from an accepted CLAUDE_SSH_RUN_FROM place and ends an orphaned Claude Code group of the CLI in that place, as build 13047a51 does. ([#1396](https://github.com/schubydoo/claustrum/pull/1396))
- On Linux the host cleaner now ends with one SIGKILL a stranded daemon whose socket folder is gone and that holds no run-dir lock, and ends each process left in its group with SIGTERM, as build 13047a51 does. ([#1396](https://github.com/schubydoo/claustrum/pull/1396))
- On Linux the daemon reads its unattended limit from `/etc/claude-desktop-ssh/settings.json` at the start, as 13047a51 does. A Claude Code spawn gets `-32010` while that file cannot be used. ([#1376](https://github.com/schubydoo/claustrum/pull/1376))
- `launcher.resolve` takes the `orManagedFolder` member of `launcherCheck` as 13047a51 does. It refuses that member with a `sha256` digest. On Linux it lists `launcher.in_managed_folder`, and with `orManagedFolder` true, a `path` of `/etc/claude-desktop-ssh/launcher` and nothing there, it checks the launcher in `/etc/claude-code`. ([#1377](https://github.com/schubydoo/claustrum/pull/1377))
- The new `-check-place` flag checks the place that `CLAUDE_SSH_RUN_FROM` names, as 13047a51 does. Every mode but `-version` and a lone `-stop` checks it first. A refused place exits 78 with one stderr line. `-probe-cli` answers `__CLI_BAD__` instead, and a refused `-serve` removes its `-token-file` unless it is a folder. ([#1373](https://github.com/schubydoo/claustrum/pull/1373))
- process.spawn now takes a non-empty envOnlyIfSent list for a start of Claude Code alone, also without launcherSuppliesCli, as 13047a51 does. server.capabilities lists process.spawn.env_only_if_sent, and starts with a list are measured on Linux, and on macOS for a launcher. ([#1382](https://github.com/schubydoo/claustrum/pull/1382))
- process.spawn now takes the hostCreds member as build 13047a51 does: a pipe at fd 99 on Linux, and a refusal on macOS and Windows. ([#1372](https://github.com/schubydoo/claustrum/pull/1372))
- On Linux and macOS the unattended end sends no group SIGKILL after a child that left at its SIGTERM, as 13047a51 does. A Claude Code child still gets its own group end, and server.capabilities lists `process.spawn.unattended_leaves_group`. ([#1384](https://github.com/schubydoo/claustrum/pull/1384))
- On Linux the daemon ends itself and its children at the unattended limit of the host settings file, as 13047a51 does. ([#1376](https://github.com/schubydoo/claustrum/pull/1376))
- git.worktree_create now answers repository_of_another_account for a repository of another account on Linux and macOS, as 13047a51 does. On Windows, where the settings copy runs, a repository that git refuses for its owner gets the unusable-git text, as 87375cc7 and 13047a51 give with an elevated daemon. ([#1371](https://github.com/schubydoo/claustrum/pull/1371))

### Fixes

- On Linux the listener check of the bridge now refuses a listener of the own user that is no daemon for the socket. It exits 79 with the kind other_process, as build 13047a51 does. ([#1418](https://github.com/schubydoo/claustrum/pull/1418))
- On Windows git.worktree_create now answers git_not_found for a git.exe or git.cmd file only in the daemon's working folder that no absolute PATH entry names, as 87375cc7 and 13047a51 do. ([#1390](https://github.com/schubydoo/claustrum/pull/1390))
- On Windows the git methods now skip a git in the daemon's working folder that no absolute PATH entry names. They run the git of a PATH folder, or answer as with no git. ([#1391](https://github.com/schubydoo/claustrum/pull/1391))
- The host cleaner now logs the Linux texts of build 13047a51 for a run dir whose socket cannot be probed and for a daemon that outlives its SIGTERM, on macOS too. ([#1396](https://github.com/schubydoo/claustrum/pull/1396))
- On Linux and macOS the launcher now replaces a link, FIFO, socket, empty folder or second-name remote-server.log with a fresh file, as 13047a51 does. ([#1370](https://github.com/schubydoo/claustrum/pull/1370))
- On Linux the place check now makes the stat, statfs, open and handle calls of build 13047a51 on each folder of the walk, so a slow FUSE mount reaches the 8 s limit as there, and a check past that limit exits without a wait for its walk. ([#1387](https://github.com/schubydoo/claustrum/pull/1387))
- This is git.worktree_remove on Windows, for a gone worktree with no .claude folder. A plain folder above baseRepo can move to a second repository after the first rev-parse --show-toplevel call of the remove. The remove then mostly keeps the branch of the same name there and answers "branchKept":true, as 13047a51 does. In the other runs that branch goes. On 13047a51 a few runs answer an error instead. ([#1410](https://github.com/schubydoo/claustrum/pull/1410))
- On Linux a child that a shutdown ends by the group SIGKILL alone now logs no exit line, as most runs of 87375cc7 and 13047a51 do. ([#1388](https://github.com/schubydoo/claustrum/pull/1388))
- On Linux a stream-json child that ignores the shutdown SIGTERM and dies by the group SIGKILL now logs no exit line, as most runs of 87375cc7 and 13047a51 do. ([#1392](https://github.com/schubydoo/claustrum/pull/1392))
- On Linux and macOS plain stream-json children ended by the shutdown SIGTERM now get a group SIGKILL after their exit, as 87375cc7 and 13047a51 do. ([#1375](https://github.com/schubydoo/claustrum/pull/1375))
- On Linux and macOS a launcher that cannot create its socket folder now prints the mkdir error and exits 1, as 87375cc7 does on macOS. ([#1370](https://github.com/schubydoo/claustrum/pull/1370))
- On Linux and Windows a failed `process.spawn` of a busy program file now gives the reason `busy`, and a file that is not a Windows program gives `not_executable`, as 87375cc7 does. ([#1369](https://github.com/schubydoo/claustrum/pull/1369))
- After the unattended stay kill of a Claude Code child, Linux sends a second group SIGKILL and macOS a signal-0 probe, as 13047a51 does. ([#1385](https://github.com/schubydoo/claustrum/pull/1385))
- On Windows the daemon and a plain `process.spawn` child no longer get `CLAUDE_SSH_CHILD` and `CLAUDE_SSH_RUN_DIR`, as 87375cc7 and 13047a51 do. ([#1378](https://github.com/schubydoo/claustrum/pull/1378))
- On Windows a denied .claude folder of git.worktree_create now reads mkdirat with the folder name, as build 13047a51 gives it. ([#1419](https://github.com/schubydoo/claustrum/pull/1419))

## 1.22.0 (2026-11-27)

[Compare with 1.21.0](https://github.com/schubydoo/claustrum/compare/v1.21.0...v1.22.0)

### Features

- On Linux, git.worktree_create now answers `git_lfs_not_found` when the git of the login shell's PATH runs and the checkout fails for a git-lfs on that PATH but neither beside that git nor on the daemon's PATH, and its stderr holds `git-lfs: not found` (a host with dash as /bin/sh). ([#1304](https://github.com/schubydoo/claustrum/pull/1304))
- On Linux and macOS the daemon now ends what an exited launcher leaves in its process group, as 87375cc7 does, unless CLAUDE_SSH_LEAVE_GROUPS is 1, and lists launcher.exit_ends_group. ([#1309](https://github.com/schubydoo/claustrum/pull/1309))
- On Linux and macOS, with no git on the daemon's PATH, the git methods and a gitRead spawn now use a git that the login shell's PATH holds as an install, and on every system git.worktree_create answers `git_not_found` with no git on the daemon's PATH and none that it uses on the login shell's PATH. ([#1304](https://github.com/schubydoo/claustrum/pull/1304))
- process.spawn now ends a child with unattendedSeconds above 0 once no connection held it for its time (60 s to 168 h), as 87375cc7 does. Linux and macOS send SIGTERM, then a group SIGKILL after at most 7 s, and retry a refused SIGTERM with no SIGKILL. Windows ends the job. ([#1305](https://github.com/schubydoo/claustrum/pull/1305))

### Fixes

- On Windows a git.worktree_remove of a gone worktree folder now refuses a daemon GIT_ALTERNATE_OBJECT_DIRECTORIES and keeps its registration and branch, as the reference does. ([#1298](https://github.com/schubydoo/claustrum/pull/1298))
- On Windows git.info, git.worktree_create and a remove of an existing worktree folder now refuse a daemon GIT_ALTERNATE_OBJECT_DIRECTORIES, as the reference does. ([#1294](https://github.com/schubydoo/claustrum/pull/1294))
- On Windows git.list_branches now refuses a daemon GIT_ALTERNATE_OBJECT_DIRECTORIES with the text of git.status, and with shadowDirOff both now run git, as the reference does. ([#1268](https://github.com/schubydoo/claustrum/pull/1268))
- The log line of the cap of the login-shell PATH reads now gives its two times in the local zone with an RFC 3339 offset, as the reference does on macOS. ([#1264](https://github.com/schubydoo/claustrum/pull/1264))
- The git.worktree_create checkout with the login shell's git now finds a git-lfs beside that git, as the reference does in shadow on Linux. ([#1363](https://github.com/schubydoo/claustrum/pull/1363))
- The git config read now keeps a `~/` include path as written, refuses an `includeIf` file with a bad line, and `-serve` with no home folder exits 2. ([#1299](https://github.com/schubydoo/claustrum/pull/1299))
- The content check of git.worktree_create now asks git about the repository again when its kept answer is 5 s old, as the reference does on Linux for a create from a sourceBranch. ([#1336](https://github.com/schubydoo/claustrum/pull/1336))
- The git.worktree_create content check now stops when one of its reads sees the `timeoutMs` deadline, and the copy step then runs only its config listing. Its log lines give the broken pipe of a batch that ends after one answer and count the trees of a read per folder depth. ([#1303](https://github.com/schubydoo/claustrum/pull/1303))
- The git.worktree_create content check now stops at the next step that sees the `timeoutMs` deadline. After a stop at the deadline, the copy step runs its config listing also with only `worktrees` in `.claude/`. At the deadline the check kills its running `cat-file --batch` helper and its commit, tree and file `hash-object` helpers. On Linux and macOS the reply waits at most 2 s for the stdout of a killed file hash. On Windows the check waits at most 3 s for the killed helpers to exit, before the rollback. ([#1320](https://github.com/schubydoo/claustrum/pull/1320))
- The content-check log line of git.worktree_create now quotes at most the first 400 bytes of the refusal text. ([#1181](https://github.com/schubydoo/claustrum/pull/1181))
- This is for Linux and macOS, and a deleted folder on macOS is claustrum's own, not measured. If git.worktree_create finds its new folder deleted, or remade empty, right after the add, it answers the failed write of `.git`. A deleted folder adds the undo clause of a failed rmdir. The empty folder, the new registration and the new branch then go. ([#1253](https://github.com/schubydoo/claustrum/pull/1253))
- A git.worktree_create on a `.git` file that names a missing path now runs the start test, as the reference does on Linux and Windows. ([#1234](https://github.com/schubydoo/claustrum/pull/1234))
- On macOS git.worktree_create of a branch now asks git about the repository before the read of its config after a hold that ends at its add. On macOS an attach add runs one more config listing before its add, as the reference does after a git.info (claustrum's own with no git.info first). Under a live hold of another request, a create with no shadowDirOff now checks out the commit id. It then runs the settle step, as the reference does on macOS for a hold that ends after the read-tree call (claustrum's own on Linux and Windows). ([#1278](https://github.com/schubydoo/claustrum/pull/1278))
- On Linux and macOS, if a link replaced the git directory of baseRepo after the add, git.worktree_create with `"shadowDirOff":true` now refuses with `unsafe_path`. ([#1223](https://github.com/schubydoo/claustrum/pull/1223))
- On Linux git.worktree_create now makes its parent folders through handles and answers the reference texts for a folder that it cannot open or search, and makes the worktree for a path that ends in /. ([#1342](https://github.com/schubydoo/claustrum/pull/1342))
- On Windows, git.worktree_create in the state shadow now makes the worktree where the `.git` folder of baseRepo has the reparse tag IO_REPARSE_TAG_PROJFS. ([#1215](https://github.com/schubydoo/claustrum/pull/1215))
- A second git.worktree_create of a repository now waits at its own add, as the reference does. ([#1257](https://github.com/schubydoo/claustrum/pull/1257))
- On Linux and macOS git.worktree_create now passes a filter that only the repository defines, with an equals sign in its name and cat as its smudge. This holds with a settings copy, as 4c111e86 does. ([#1289](https://github.com/schubydoo/claustrum/pull/1289))
- With no excludes value stored before, a git request after one with `"sessionFoldersOff":true` reads the global excludes setting again. It no longer uses the value read under the switch. ([#1199](https://github.com/schubydoo/claustrum/pull/1199))
- On Windows a git.worktree_create in the state fallback-git now runs the rev-parse --show-toplevel pair before the add, as the reference does. ([#1362](https://github.com/schubydoo/claustrum/pull/1362))
- On Windows, with a settings copy, git.worktree_create now succeeds with a filter that only the repository defines with = in its name and `smudge = cat`, as the reference does. ([#1269](https://github.com/schubydoo/claustrum/pull/1269))
- On Windows the git methods now answer a .git file that goes through a link to a network path as the reference does. ([#1365](https://github.com/schubydoo/claustrum/pull/1365))
- With git 2.56, git.info, git.status, git.list_branches, git.worktree_create and git.worktree_remove (with worktreeRoot on Linux and macOS, of a gone worktree on Windows) now answer a `.git` file to a missing git directory as with an older git. ([#1235](https://github.com/schubydoo/claustrum/pull/1235))
- A failed git start test during a request with sessionFoldersOff is no longer kept, so a later request finds git again. ([#1163](https://github.com/schubydoo/claustrum/pull/1163))
- A file at the daemon's git-shadow folder, or on Linux and macOS a FIFO or link, now gets a new folder. git.info works in a search-only one. ([#1208](https://github.com/schubydoo/claustrum/pull/1208))
- After a kept failure, the next start test replaces a file, or on Linux and macOS a FIFO or link, at the daemon's git-shadow folder. ([#1249](https://github.com/schubydoo/claustrum/pull/1249))
- On Linux and macOS, git.status with a regular file inside a repository as baseRepo now asks git about that repository, and a failure of that call answers its error. ([#1165](https://github.com/schubydoo/claustrum/pull/1165))
- On Linux and macOS, git.status with a file link as baseRepo now judges the folder of the link's target. ([#1229](https://github.com/schubydoo/claustrum/pull/1229))
- On Linux and macOS the `status` call of git.status now has its `lfs.storage` item right after `--work-tree`, as the reference does on Linux and Windows. ([#1243](https://github.com/schubydoo/claustrum/pull/1243))
- With no git on the daemon's PATH and none that it uses on the login shell's PATH, git.status now answers `isRepo: false` for a linked worktree. A git that PATH finds later in a session folder gets its passing-over line. ([#1179](https://github.com/schubydoo/claustrum/pull/1179))
- The `git version` call after a failed config listing now keeps the daemon's `LC_ALL` and `LANGUAGE`, and the one after a failed `--attr-source` probe keeps the environment of the probe. ([#1273](https://github.com/schubydoo/claustrum/pull/1273))
- A `gitRead` spawn skips the login shell's SSH agent step and uses up no try. 87375cc7 and 4c111e86 do so on Linux at a first run. ([#1310](https://github.com/schubydoo/claustrum/pull/1310))
- On Windows, git.info on a folder whose stat fails with ERROR_INVALID_NAME now refuses before the start test, with no git call but the first excludes read. ([#1346](https://github.com/schubydoo/claustrum/pull/1346))
- git.info with "sessionFoldersOff":true alone no longer keeps its start test. Its reply has no settingsControl member until a plain request keeps a state, as the reference does. The first such request is measured on Linux, macOS and Windows, the later orders on Linux only. ([#1284](https://github.com/schubydoo/claustrum/pull/1284))
- On macOS and Windows, a git.info with "sessionFoldersOff":true after a request without it now keeps the settingsControl member "shadow", as the reference does. ([#1274](https://github.com/schubydoo/claustrum/pull/1274))
- On Linux with `-keep-children`, the end of a launcher's group sends no SIGKILL after a shutdown that began before its last test. ([#1323](https://github.com/schubydoo/claustrum/pull/1323))
- On Linux and macOS a child whose start returns after the shutdown began gets no signal at the shutdown. ([#1166](https://github.com/schubydoo/claustrum/pull/1166))
- On Linux the launcherCheck of launcher.resolve and process.spawn now tests the write bits of an item before its owner, refuses the uid of the login as ownerUid, takes ownerUid 65534 only with a digest, and names a folder behind a link by its real path, as the reference does. ([#1275](https://github.com/schubydoo/claustrum/pull/1275))
- On Windows launcher.resolve now answers every launcherCheck object, with or without a path and with members of another type, such as "path":5, as unusable with the fault windows_host, and a repeat of that answer logs no new line, as the reference does for each measured shape. ([#1270](https://github.com/schubydoo/claustrum/pull/1270))
- On macOS a launcher.resolve refusal of a managed launcher value that is not a string now carries the fault other. ([#1171](https://github.com/schubydoo/claustrum/pull/1171))
- On Linux the end of an exited launcher logs its SIGTERM line after its group SIGKILL, and after the refusal line of a refused one, as the reference does. ([#1333](https://github.com/schubydoo/claustrum/pull/1333))
- The launcher check now ends its text for a launcher or folder that other accounts can change after "Remove that write access." ([#1151](https://github.com/schubydoo/claustrum/pull/1151))
- After a good checkout, git.worktree_create now keeps the downloaded Git LFS objects after the settle call, right before the reply, as the reference does on macOS. ([#1247](https://github.com/schubydoo/claustrum/pull/1247))
- The keep of Git LFS objects during the checkout of git.worktree_create now runs every 2 s on Linux and macOS, not every second. ([#1225](https://github.com/schubydoo/claustrum/pull/1225))
- On Linux and macOS process.spawn now refuses a sessionFoldersOff that is not a bool or null. It answers Invalid params and starts no child, as 4c111e86 does for 1, a text, 0 and an object. ([#1288](https://github.com/schubydoo/claustrum/pull/1288))
- With no git on the daemon's PATH and none that it uses on the login shell's PATH, git.list_branches now answers isRepo false with no branches. This answer replaces the git cannot run error and follows the reference on Linux and macOS (on Windows it is claustrum's own). ([#1266](https://github.com/schubydoo/claustrum/pull/1266))
- With no git on the daemon PATH, git.info, git.list_branches and, on Linux and macOS, git.status now make no git-shadow folder or lock file, as the reference does on Linux. ([#1364](https://github.com/schubydoo/claustrum/pull/1364))
- On macOS the Git LFS keep of `git.worktree_create` now ends at the first object without room, as 4c111e86 and 87375cc7 do, its copy computes the sha256 in the same pass, a keep during the checkout runs until git exits, and a failed checkout keeps by copy under one 3 s bound for the whole pass. ([#1330](https://github.com/schubydoo/claustrum/pull/1330))
- On macOS the daemon now logs the `files.realpath` start line at each start, as 4c111e86 and 87375cc7 do. ([#1315](https://github.com/schubydoo/claustrum/pull/1315))
- The `baseRepo` marker walk counts a dangling `.claude-managed-worktrees` link and skips a marker beside a dangling `.git` link. ([#1194](https://github.com/schubydoo/claustrum/pull/1194))
- A failed start test where no git can start is no longer kept, so the next git request tests again and runs a git that it can now use, as 87375cc7 does on Linux and Windows. ([#1304](https://github.com/schubydoo/claustrum/pull/1304))
- A connection that never showed the token and sends a bad line no longer logs a failed write of its parse-error reply. ([#1192](https://github.com/schubydoo/claustrum/pull/1192))
- server.capabilities now lists git.worktree_create.not_found_codes on every system and files.realpath.how_far on Windows, as 87375cc7 does. ([#1306](https://github.com/schubydoo/claustrum/pull/1306))
- A git request no longer waits at a FIFO in place of a folder of the daemon at most of its opens. ([#1178](https://github.com/schubydoo/claustrum/pull/1178))
- Without shadowDirOff, each git call now repeats the start test while session folders are off. This holds until a state is kept, and each call reads the excludes again too, as the reference does on Linux. ([#1293](https://github.com/schubydoo/claustrum/pull/1293))
- The long-running hash-object of the content check of git.worktree_create now reads each object from its own file in a .readback-scratch-<n> folder, removed after its answer. ([#1256](https://github.com/schubydoo/claustrum/pull/1256))
- files.realpath of a path below a regular file now answers exists false, as the reference does, in place of error 20. ([#1265](https://github.com/schubydoo/claustrum/pull/1265))
- On Linux and macOS, files.realpath of a file with a trailing "/" now answers {"exists":false}, also with missingLeaf. A link to a file and a FIFO answer the same. The reference does so on Linux (macOS: not measured). ([#1279](https://github.com/schubydoo/claustrum/pull/1279))
- On macOS the files.realpath start line now waits a short time for the login shell read, so a fast shell logs its PATH line first, as 87375cc7 does in most runs. ([#1335](https://github.com/schubydoo/claustrum/pull/1335))
- A predecessor's process group that outlives the start-up SIGKILL now logs `[process.Registry] WARNING group <pgid> survived SIGKILL; keeping its record for the next start`. ([#1232](https://github.com/schubydoo/claustrum/pull/1232))
- On Linux and macOS a refused group SIGKILL of a `process.kill` `KILL` to an ended child now answers the `-32603` error, as 87375cc7 does. ([#1329](https://github.com/schubydoo/claustrum/pull/1329))
- After a refused group SIGKILL the daemon now logs the unattended line of 87375cc7, and on Linux also its launcher line. Its cleanup line counts no child whose sweep SIGKILL was refused, unless the sweep sent it a SIGTERM first. When the drain kill of a plain child took the claim, the shutdown wait now ends at its reap. ([#1325](https://github.com/schubydoo/claustrum/pull/1325))
- On Windows, under an absolute daemon GIT_DIR of another repository and no daemon GIT_COMMON_DIR, a folder whose own git directory fails the trust check now gets that refusal, except git.info with shadowDirOff. ([#1356](https://github.com/schubydoo/claustrum/pull/1356))
- A git.worktree_remove of a baseRepo that does not exist, with no repository above it on a network share and no daemon GIT_DIR, now runs no start test and no git version, as the reference does on Windows. ([#1300](https://github.com/schubydoo/claustrum/pull/1300))
- If another folder or a link replaces the worktree folder between the open and the identity check of the delete step of git.worktree_remove, the reply is now "failed to remove worktree: `<leaf name>` was replaced while the daemon was using it". Nothing is deleted, as before. The text is measured on Linux, as 4c111e86 answers, and macOS and Windows are claustrum's own. ([#1271](https://github.com/schubydoo/claustrum/pull/1271))
- On Windows a git.worktree_remove of a live worktree keeps both registrations when baseRepo leads to another folder at its registration delete. That holds only with no held git directory and a git directory reached through baseRepo's path. ([#1344](https://github.com/schubydoo/claustrum/pull/1344))
- On Windows a git.status whose baseRepo is a share junction reads no excludes while none are stored, and git.info reads them, as the reference does. ([#1302](https://github.com/schubydoo/claustrum/pull/1302))
- On macOS a new `.git/worktrees` folder of a shared repository now gets its shared mode without the set-group-ID bit when `.git` has a group that the user is not in. ([#1206](https://github.com/schubydoo/claustrum/pull/1206))
- On Linux a child that a shutdown ends now logs its exit line, as it already did on Windows. ([#1195](https://github.com/schubydoo/claustrum/pull/1195))
- On Linux and macOS a shutdown now ends the process group of a plain child whose leader stayed in that group and exited while a process still holds its output pipes, as the reference does. ([#1319](https://github.com/schubydoo/claustrum/pull/1319))
- On Linux a shutdown no longer waits 1 s for a child whose SIGKILL failed with EPERM. ([#1334](https://github.com/schubydoo/claustrum/pull/1334))
- On Linux and macOS the `server.shutdown` reply now races the close of the connection, so a client can read EOF with no reply. ([#1176](https://github.com/schubydoo/claustrum/pull/1176))
- process.spawn answers Invalid params and starts no child for a cliTempRoot text or object, and a refused gitRead combine logs its failed-start line. ([#1152](https://github.com/schubydoo/claustrum/pull/1152))
- On Linux, process.spawn with no launcherCheck refuses Claude Code's own path as a launcher with "launcherFault":"other" now. ([#1285](https://github.com/schubydoo/claustrum/pull/1285))
- On Windows a process.spawn with "sessionFoldersOff":1 now gets Invalid params, as the reference does. ([#1267](https://github.com/schubydoo/claustrum/pull/1267))
- process.spawn now refuses an unattendedSeconds that is not a whole number, is negative, or comes with a pty object with a valid key, a linkBound object, gitRead, cliTempRootEnd or a Claude Code start without --no-session-persistence, as the reference build 87375cc7 does. ([#1280](https://github.com/schubydoo/claustrum/pull/1280))
- After a failed call that makes the git-shadow test repository, the brackets at the end of the error hold the stdout of the second `git version` call only, as the reference does on Linux. ([#1252](https://github.com/schubydoo/claustrum/pull/1252))
- On Windows git.status now gives the status for a baseRepo with a junction before its last component. ([#1228](https://github.com/schubydoo/claustrum/pull/1228))
- On Windows a git.worktree_create whose timeoutMs stops the checkout no longer waits for a process that holds only the standard output of git, as the reference does. ([#1339](https://github.com/schubydoo/claustrum/pull/1339))
- On Linux and macOS, while the private temp folder step of a temp dir goes on after its 2 s limit, a spawn with that temp dir now gets the text of the limit at once instead of after another 2 s. ([#1239](https://github.com/schubydoo/claustrum/pull/1239))
- On Linux and macOS, a spawn whose own private temp folder step does not answer in 2 s now logs that the temp dir has not answered and that Claude Code starts anyway. ([#1241](https://github.com/schubydoo/claustrum/pull/1241))
- On Linux and macOS process.spawn now tests the inherited temp folders one after another, with up to 2 s for each. So two folders that do not answer delay the reply about 4 s, as the reference does on Linux. ([#1276](https://github.com/schubydoo/claustrum/pull/1276))
- On Linux and macOS, a private temp folder keeps its flock after its last child ends, while the daemon still checks it. ([#1258](https://github.com/schubydoo/claustrum/pull/1258))
- On Linux and macOS, a spawn with a private temp folder in another temp dir that answers now gets its folder at once while the mount of a held private temp folder does not answer, instead of getting none after 2 s. ([#1259](https://github.com/schubydoo/claustrum/pull/1259))
- On Linux and macOS, a private temp folder step that answers after its 2 s limit now logs its line and records its folder, so the next spawn gets that folder instead of a new one. ([#1244](https://github.com/schubydoo/claustrum/pull/1244))
- On Linux and macOS, a check of a private temp folder that has not answered after 4 s now logs that the folder's name does not answer, and logs that all is well again once the check answers with all well. ([#1231](https://github.com/schubydoo/claustrum/pull/1231))
- The docs and the `-help` text now say that `-token-fd` works only on Linux and macOS, because on Windows it fails and starts no daemon. ([#1189](https://github.com/schubydoo/claustrum/pull/1189))
- server.capabilities now lists process.spawn.unattended_seconds after process.spawn.refuses_given_up_id, as 87375cc7 does. ([#1305](https://github.com/schubydoo/claustrum/pull/1305))
- On Windows the checkout folder of git.worktree_create in the daemon folder is now named .checkout-<n>, not .index-<n>. ([#1255](https://github.com/schubydoo/claustrum/pull/1255))
- On Windows a create of a branch now asks git about the repository right after its worktree add, as the reference daemon does. ([#1191](https://github.com/schubydoo/claustrum/pull/1191))
- On Windows a create after a moved junction gives the reply and the toplevel call of the reference. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows git.worktree_create now runs the show-toplevel pair after the add listing of a first create in the state shadow, and the ssh door read before the second checkout listing, as the reference does. ([#1345](https://github.com/schubydoo/claustrum/pull/1345))
- On Windows a create runs its checkout in the resolved leaf, so a junction moved right before a checkout that succeeds leaves the new target unchanged. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows a failed create follows the reference when a junction in baseRepo moves to a second repository. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows, with an absolute `GIT_DIR` of a folder and no `GIT_COMMON_DIR` in the daemon environment, a git request with a settings copy now pins the git directory of its own trusted walk and sends the daemon `GIT_DIR` to none of its calls on the repository.
- On Windows the excludes read of git.status now runs without five git variables of the daemon environment, as the reference does: GIT_ALTERNATE_OBJECT_DIRECTORIES, GIT_CONFIG_PARAMETERS, GIT_NO_REPLACE_OBJECTS, GIT_REPLACE_REF_BASE and GIT_SHALLOW_FILE. ([#1287](https://github.com/schubydoo/claustrum/pull/1287))
- On Windows the git calls now keep a GIT_SSL_CAINFO whose value starts with two slashes, such as `\\\x`, and drop an empty GIT_ALTERNATE_OBJECT_DIRECTORIES, as the reference does. ([#1268](https://github.com/schubydoo/claustrum/pull/1268))
- On Windows, the git calls of `git.status` now place the `lfs.storage` item after `--work-tree` and resolve a junction in `path` for the top-level check. ([#1180](https://github.com/schubydoo/claustrum/pull/1180))
- In the state shadow on Windows the git methods now make their calls as with no daemon GIT_DIR and GIT_COMMON_DIR, as the reference does. A remove and a create then act on the repository of baseRepo. ([#1359](https://github.com/schubydoo/claustrum/pull/1359))
- On Windows, `-install` no longer prints the final download progress line when the rename of the new CLI fails. ([#1177](https://github.com/schubydoo/claustrum/pull/1177))
- On Windows the daemon tests its child jobs at start. After a failed test each process.spawn runs outside a job and answers outsideJob:true. ([#1219](https://github.com/schubydoo/claustrum/pull/1219))
- On Windows the start test of the child jobs fails at once and ends its job when the resume of its child leaves the child asleep. ([#1224](https://github.com/schubydoo/claustrum/pull/1224))
- On Windows git.info and git.list_branches read the config of a junction path through its target, so a junction to a bare repository passes. ([#1203](https://github.com/schubydoo/claustrum/pull/1203))
- On Windows, git.worktree_remove of a worktree leaf that is a junction now puts the path in backticks in its refusal text. ([#1222](https://github.com/schubydoo/claustrum/pull/1222))
- On Windows a remove with a junction between baseRepo and the worktree now answers success, deletes the branch and keeps the folder. A junction moved during a create or remove can add or delete a same-named branch in a second repository, and D19 is retired. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows the git methods now find a repository from the real path of a junction, as the reference does. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows, `process.spawn` refuses a `pty` object with a valid key with `this host's helper cannot open a terminal`, as 4c111e86 and 87375cc7 do on the measured Windows host, and on all systems a `linkBound` spawn with a launcher logs its failed-start line. ([#1313](https://github.com/schubydoo/claustrum/pull/1313))
- On Windows a launcher.resolve with no launcherCheck now lets the next equal refusal log its line again, as the reference does. ([#1296](https://github.com/schubydoo/claustrum/pull/1296))
- On Windows the git methods now judge each hop of a link and refuse a chain that leaves the local drives. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- If git names another git directory, a Windows remove in the state shadow asks git again under an ignored daemon GIT_DIR. In fallback-git the Windows repository calls drop that GIT_DIR. Two Windows shadowDirOff create replies follow the reference. ([#1361](https://github.com/schubydoo/claustrum/pull/1361))
- On Windows a .git folder with the ProjFS reparse tag works as a plain folder in git.info, git.status, git.list_branches and git.worktree_remove, and a worktree folder with it in git.status. A path below a folder that cannot be looked into is refused. ([#1169](https://github.com/schubydoo/claustrum/pull/1169))
- On Windows files.realpath now follows the reference in five cases. A path on a SUBST drive gives its real path. A path with a colon after the drive letter is refused. A path on a mapped network drive gives no_usable_name. So does a missing name behind a network link. A chain of 32 junctions gives error 1921. ([#1277](https://github.com/schubydoo/claustrum/pull/1277))
- On Windows, `files.realpath` now follows a junction to a drive path, both for the junction itself and for a name below it. ([#1174](https://github.com/schubydoo/claustrum/pull/1174))
- On Windows the files.realpath no_usable_name and too_many_links replies now carry the members of the newer reference. A path on a mapped network drive gets atLetter "share". A network place reached through a link, and a too_many_links reply for a link loop or chain, get stoppedShort true. A name below a link loop now gives error 1921. ([#1283](https://github.com/schubydoo/claustrum/pull/1283))
- On Windows a remove now refuses a junction to a device path and a ".." after a junction in alternates. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows a git.worktree_remove with no shadowDirOff and no daemon GIT_COMMON_DIR, whose `.git` file of baseRepo becomes a link during the delete, now keeps the branch of the second repository and refuses as 87375cc7 does. ([#1358](https://github.com/schubydoo/claustrum/pull/1358))
- On Windows a remove follows the reference when a link replaces .git during the tree delete. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows a folder that denies List now fails the repository walk. A remove that holds its git directory drops the registration through that handle. ([#1324](https://github.com/schubydoo/claustrum/pull/1324))
- On Windows git.worktree_remove without worktreeRoot, on a folder with no repository whose listing passes, with no daemon GIT_DIR or an absolute one that names the `.git` folder of a repository, and no daemon GIT_COMMON_DIR, now runs the listing and the rev-parse one time, not two times, as the reference does in the state shadow. ([#1352](https://github.com/schubydoo/claustrum/pull/1352))
- On Windows a create on a network share whose `.git` git refuses names that `.git`, and a remove of a gone worktree there succeeds and deletes nothing. ([#1209](https://github.com/schubydoo/claustrum/pull/1209))
- On Windows the git methods log a share that does not exist, name the folder of a share that denies the account, and refuse a link on a share. ([#1168](https://github.com/schubydoo/claustrum/pull/1168))
- On Windows the five git methods that look at a share now name the first folder below the share root when every look on the share fails, as the reference does. A git.worktree_create or git.worktree_remove of a folder one folder below the top of a repository on a share now gets the answers of the repository folder. ([#1282](https://github.com/schubydoo/claustrum/pull/1282))
- On Windows git.info, git.worktree_create and git.worktree_remove of a missing folder below a repository on a share now ask git about that repository, as 4c111e86 does. ([#1297](https://github.com/schubydoo/claustrum/pull/1297))
- On Windows, `git.info` with `"shadowDirOff":true` and an 8.3 short daemon `GIT_DIR` of its repository and no daemon `GIT_COMMON_DIR` now runs its two `--git-dir=` calls at the long name. ([#1353](https://github.com/schubydoo/claustrum/pull/1353))
- On Windows the daemon logs once that it ignores a daemon GIT_DIR and a daemon GIT_COMMON_DIR, as the reference does. ([#1357](https://github.com/schubydoo/claustrum/pull/1357))
- On Windows git.status now drops the name before a .. first, also a missing name, as the reference does, so such a baseRepo is judged as its cleaned path. A path folder that cannot be opened now answers isRepo false before the git calls in the git directory. ([#1292](https://github.com/schubydoo/claustrum/pull/1292))
- On Windows the git methods now make the third call about a repository that git refuses, as the reference does, and the replies do not change. ([#1290](https://github.com/schubydoo/claustrum/pull/1290))
- On Windows a git call now keeps a list entry or program value with two leading slashes and more text. ([#1295](https://github.com/schubydoo/claustrum/pull/1295))
- On Windows git.worktree_create with a file or a junction at .git\worktrees, and git.info on a folder whose stat fails with ERROR_INVALID_NAME now answer as the reference does, and git.worktree_remove with a refused config reads the config once. ([#1340](https://github.com/schubydoo/claustrum/pull/1340))
- On Linux and macOS git.worktree_create follows the reference in four more states of a staged add. One is a daemon GIT_COMMON_DIR. ([#1218](https://github.com/schubydoo/claustrum/pull/1218))
- A create whose content check cannot hash the commit now answers `worktree_verify_retry` with a try-again text, as 87375cc7 does on Windows for a git hash of the commit that exits 1. ([#1360](https://github.com/schubydoo/claustrum/pull/1360))
- git.worktree_create now makes the excludes read of a first request before a git directory trust refusal, as git.status does. ([#1182](https://github.com/schubydoo/claustrum/pull/1182))
- A `git.worktree_create` on a `baseRepo` that does not exist now answers `not_a_repo` with no git start test and no `git version` call. ([#1198](https://github.com/schubydoo/claustrum/pull/1198))
- Under the off switch git.worktree_create matches the reference for a git-directory call that exits 1, a replaced leaf, and a missing worktrees folder on Linux and macOS. ([#1167](https://github.com/schubydoo/claustrum/pull/1167))
- On Windows, git.worktree_create refuses a bad leaf after the add with shadowDirOff, and keeps a leaf whose .git file went. ([#1201](https://github.com/schubydoo/claustrum/pull/1201))
- `git.worktree_create` with `worktreeRoot` now refuses a root below a `.claude-managed-worktrees` folder or dangling link, as it already did below a marker file. ([#1190](https://github.com/schubydoo/claustrum/pull/1190))
- Three worktree texts changed. A failed create says "the new folder" for its staged path. A remove quotes a link leaf in backticks and on Windows shows a bad `commondir`. ([#1187](https://github.com/schubydoo/claustrum/pull/1187))

## 1.21.0 (2026-11-17)

[Compare with 1.20.0](https://github.com/schubydoo/claustrum/compare/v1.20.0...v1.21.0)

### Features

- On Linux and macOS the checkout of `git.worktree_create` in the state `shadow` keeps its index in a `.checkout-<n>` folder of the git-shadow folder of the daemon. ([#1058](https://github.com/schubydoo/claustrum/pull/1058))
- On Linux a process.spawn with cliTempRoot gives Claude Code the folder t inside a new ccd-<10 hex> folder, gives no folder beside a link or file entry, and counts held folders toward the cap of 8. ([#1065](https://github.com/schubydoo/claustrum/pull/1065))
- On Linux the daemon watches each private temp folder of a cliTempRoot spawn, ends a child that asked with cliTempRootEnd when the folder is lost, and lists the lost folder in the next reply with a cliTempRoot member. ([#1065](https://github.com/schubydoo/claustrum/pull/1065))
- A child of `process.spawn` gets `CLAUDE_SSH_TAKES_COMMONDIR_PLACEHOLDER=1` unless the `env` of the request gives a value of that name. ([#1085](https://github.com/schubydoo/claustrum/pull/1085))
- On Linux and macOS `git.worktree_create` goes on in the copy when a link to it replaces `.git` right after `rev-parse --absolute-git-dir`. ([#1096](https://github.com/schubydoo/claustrum/pull/1096))
- The new method files.find walks up to 8 folders on Linux and macOS and lists the regular files whose path ends with a suffix, with no write or delete. ([#1061](https://github.com/schubydoo/claustrum/pull/1061))
- `process.spawn` refuses an id that `process.kill`, `process.killAndWait` or `process.reattach` asked for while no process had it, for about 15 minutes, and `server.capabilities` lists `process.spawn.refuses_given_up_id`. ([#1060](https://github.com/schubydoo/claustrum/pull/1060))
- On Linux the launcher check gives new texts for NFS, FUSE, SMB and the own uid. `server.capabilities` lists two new launcher features there. ([#1055](https://github.com/schubydoo/claustrum/pull/1055))
- On Linux and macOS git.worktree_create answers worktree_no_space or worktree_quota when git-lfs fills the disk of its private store, and the daemon lists git.worktree_create.lfs_error_codes. ([#1081](https://github.com/schubydoo/claustrum/pull/1081))
- On Linux and macOS a failed LFS checkout of `git.worktree_create` gets a new note for a full disk, a full quota or a missing object. The checkout copies no local object that would leave less than 1 GiB free, and the failure then names the space. The ssh note now also follows a cut text with `Error downloading object` on every system, also when the cut drops `smudge filter lfs failed`. ([#1064](https://github.com/schubydoo/claustrum/pull/1064))
- In the state `shadow` on Linux and macOS, `git.worktree_create` stops a checkout when a Git LFS download leaves under a tenth of the free space that its disk had at the start, and answers `worktree_lfs_no_space`. ([#1100](https://github.com/schubydoo/claustrum/pull/1100))
- On Linux and macOS `git.worktree_create` answers `worktree_lfs_not_kept` when its `timeoutMs` expires during the checkout after long Git LFS copies. ([#1091](https://github.com/schubydoo/claustrum/pull/1091))
- On Linux and macOS the checkout of `git.worktree_create` in the state `shadow` uses a private Git LFS store in its `.checkout-<n>` folder. Local objects come from the store of the repository, and downloaded objects go back to it when its disk has 1 GiB free beyond the object. Then stale `.claude-` temp files in the shard of a kept object go. `server.capabilities` lists `git.worktree_create.own_lfs_store` there. ([#1063](https://github.com/schubydoo/claustrum/pull/1063))
- On macOS a process.spawn with cliTempRoot can get the private temp folder beside an unfit folder in CLAUDE_CODE_TMPDIR. A child that asked with cliTempRootEnd ends when that folder is lost. ([#1073](https://github.com/schubydoo/claustrum/pull/1073))
- On Linux the peer check refuses a caller with `out_of_resources` when a step runs out of files or memory or a user link is gone. `server.capabilities` lists `server.peer_check.out_of_resources` and `server.peer_check.absence_shown`. ([#1079](https://github.com/schubydoo/claustrum/pull/1079))
- `process.spawn` answers a `pty` member that is no object with `Invalid params`, and a `pty` object with no valid key with `A terminal needs a key of 32 bytes in hex`, and starts no child. ([#1090](https://github.com/schubydoo/claustrum/pull/1090))
- Git requests go on after a `flock` error of `ENOLCK` on Linux. The `git-shadow` sweep then removes such a stale folder only past 7 days. ([#1070](https://github.com/schubydoo/claustrum/pull/1070))
- On Linux and macOS `git.worktree_create` refuses a folder or `.git` that it cannot search, and answers `not_a_repo` for an empty `.git` in another account's folder. ([#1111](https://github.com/schubydoo/claustrum/pull/1111))
- `git.worktree_create` refuses a `.git` that git cannot use with a new text in place of `not_a_repo`, takes a `commondir` of `./.`, and `server.capabilities` lists `git.worktree_create.unusable_git_refused`. ([#1060](https://github.com/schubydoo/claustrum/pull/1060))

### Fixes

- The daemon logs a failed accept of the socket as `[Server] accept error (retrying): <error>`, with no delay in the text. ([#1088](https://github.com/schubydoo/claustrum/pull/1088))
- The daemon retries a failed accept of the socket every 100 ms, with no growing delay. ([#1094](https://github.com/schubydoo/claustrum/pull/1094))
- On Linux and macOS the bound stops of -install and -probe-cli send their group kill only before the stopped run is reaped. ([#1110](https://github.com/schubydoo/claustrum/pull/1110))
- A private temp folder whose state keeps changing logs 49 change lines, then one line that it is logged no more unless it is lost. ([#1146](https://github.com/schubydoo/claustrum/pull/1146))
- A cliTempRootEnd child also ends when a mount, a file or a link takes the place of its private temp folder, its t or the temp dir, or the temp dir becomes writable by others. ([#1120](https://github.com/schubydoo/claustrum/pull/1120))
- On Linux and macOS one check every 2 s looks at the held private temp folders together, and a folder stays checked after its last child ended. ([#1129](https://github.com/schubydoo/claustrum/pull/1129))
- Each later reply with a cliTempRoot member lists the last 16 lost private temp folders, with the words changed, anothers and open. ([#1120](https://github.com/schubydoo/claustrum/pull/1120))
- A process.spawn with cliTempRoot answers `out of reach` for a temp dir that cannot be searched and names a failed mkdir in `whyNot`. A temp dir whose attributes cannot be read gives no member. ([#1109](https://github.com/schubydoo/claustrum/pull/1109))
- A process.spawn with cliTempRoot makes at most 8 new private temp folders in a minute, and the next spawn that needs one gets the text of the cap and no folder. ([#1122](https://github.com/schubydoo/claustrum/pull/1122))
- In `shadow`, the content check of `git.worktree_create` passes a good Git LFS file under `.claude` and refuses wrong LFS bytes with the LFS text. ([#1108](https://github.com/schubydoo/claustrum/pull/1108))
- In `git.worktree_create` the content check leaves out a file that a sparse checkout did not write. ([#1118](https://github.com/schubydoo/claustrum/pull/1118))
- On Linux, as measured, git.worktree_create in the state fallback-git without shadowDirOff checks out the commit of its new branch and runs the settle step. With worktreeRoot its pair before the add names worktreePath as the work tree. In the state shadow it then runs the location calls again after the add and after the checkout. ([#1075](https://github.com/schubydoo/claustrum/pull/1075))
- On Linux two `git.worktree_create` requests of one repository check out at the same time. ([#1114](https://github.com/schubydoo/claustrum/pull/1114))
- With `"shadowDirOff": true`, `git.worktree_create` at a gone leaf that a locked entry still names answers with the text of git. ([#1096](https://github.com/schubydoo/claustrum/pull/1096))
- `git.worktree_create` records the git directory of `baseRepo` as a session folder right after `rev-parse --absolute-git-dir`, so a failed add or a later refusal keeps the record. ([#1092](https://github.com/schubydoo/claustrum/pull/1092))
- `git.worktree_create` writes the session-folder record of `baseRepo` again when an earlier record of it was deleted. ([#1096](https://github.com/schubydoo/claustrum/pull/1096))
- On Linux and macOS, `git.worktree_create` starts the refusal of a git directory swapped after the listing of the add with `cannot add a worktree: `. ([#1096](https://github.com/schubydoo/claustrum/pull/1096))
- On Linux and macOS `git.worktree_create` succeeds when the folder of the daemon has mode 0300. ([#1099](https://github.com/schubydoo/claustrum/pull/1099))
- On Linux and macOS the daemon drops `CLAUDE_SSH_CHILD` and `CLAUDE_SSH_RUN_DIR` of the launcher from its own environment and ends it with `CLAUDE_SSH_DAEMON_CHILD=1`. ([#1080](https://github.com/schubydoo/claustrum/pull/1080))
- On Linux and macOS the deadline stop of the git.worktree_create checkout sends its group kill only before git is reaped. ([#1104](https://github.com/schubydoo/claustrum/pull/1104))
- On Linux and macOS the git.worktree_create checkout sends the group kill of a drain overrun only before git is reaped. ([#1119](https://github.com/schubydoo/claustrum/pull/1119))
- In the state `shadow` a git.worktree_create succeeds when the entry of another worktree holds an empty `commondir`. ([#1088](https://github.com/schubydoo/claustrum/pull/1088))
- On Linux and macOS a failed `git.worktree_create` add removes a file or a link put in place of the leaf, and a leaf replaced before the add gets the `has no .git file` refusal. ([#1089](https://github.com/schubydoo/claustrum/pull/1089))
- `git.worktree_create` removes the empty folder of a failed add by its name through a handle of its parent folder on Linux and macOS. ([#1083](https://github.com/schubydoo/claustrum/pull/1083))
- On Linux a failed checkout of `git.worktree_create` now kills the process group of its git before the reap, which ends a member that still runs. ([#1138](https://github.com/schubydoo/claustrum/pull/1138))
- `files.find` logs one line when all 4 walks that may run at once are past their deadlines and still run. ([#1117](https://github.com/schubydoo/claustrum/pull/1117))
- `files.find` gives `leadsTo` `other` to a relative link target that passes through a linked parent folder, unless that parent is a relative link to a folder in the root. ([#1074](https://github.com/schubydoo/claustrum/pull/1074))
- With two roots, `files.find` sorts its paths by the number of names below their own root, then by bytes. ([#1131](https://github.com/schubydoo/claustrum/pull/1131))
- The refusal of a `gitRead` spawn that cannot be combined names `cliTempRootEnd` in its list of members. ([#1117](https://github.com/schubydoo/claustrum/pull/1117))
- A `process.spawn` with `"gitRead":true` accepts `git diff --no-color HEAD`, which it refused before. ([#1068](https://github.com/schubydoo/claustrum/pull/1068))
- The git child of a `gitRead` spawn gets `CLAUDE_SSH_TAKES_COMMONDIR_PLACEHOLDER` after `GIT_INDEX_FILE`, before the run dir entries. ([#1117](https://github.com/schubydoo/claustrum/pull/1117))
- `process.spawn` keeps at most 4096 given-up ids: a full set first drops its expired ids, and a give-up that finds no room is dropped. ([#1074](https://github.com/schubydoo/claustrum/pull/1074))
- On Linux the launcher check with no digest refuses tmpfs, ramfs, overlay and btrfs with no real device when `/sys/class/bdi` lists 9p or cannot be read, and an ext4 or XFS type with no disk behind it. It takes the `/` on NFS and owner texts of the reference. ([#1116](https://github.com/schubydoo/claustrum/pull/1116))
- On Linux a refused `launcherCheck` of `launcher.resolve` logs no line when its reason repeats the last answer, until a usable answer or another reason comes between. ([#1124](https://github.com/schubydoo/claustrum/pull/1124))
- On Linux the launcher check refuses a launcher that the account cannot run before it tests the folders above it, so the fault is `missing`, not `writable`. ([#1062](https://github.com/schubydoo/claustrum/pull/1062))
- On Linux the launcher check with no digest refuses 9p, AFS, Ceph, GFS2, Lustre, GPFS, OCFS2, VxFS and unknown file system kinds, and a disk kind with no real device while `/sys/class/bdi` lists a 9p share. ([#1078](https://github.com/schubydoo/claustrum/pull/1078))
- On Linux and macOS, with a settings copy, the reply of a failed Git LFS checkout of `git.worktree_create` ends before the `Errors logged to` line of git-lfs, and Windows keeps the line. On Linux and macOS a missing object on a git-lfs server gets the note of a missing file. ([#1113](https://github.com/schubydoo/claustrum/pull/1113))
- On Linux and macOS the checkout of `git.worktree_create` in the state `shadow` keeps no downloaded Git LFS object whose bytes do not match its oid. ([#1087](https://github.com/schubydoo/claustrum/pull/1087))
- After a good checkout or a deadline on Linux and macOS, the Git LFS keep of `git.worktree_create` in `shadow` copies a downloaded object into the store of the repository, and keeps nothing after a full disk or a copy past its time bound. ([#1101](https://github.com/schubydoo/claustrum/pull/1101))
- On Linux in `shadow`, `git.worktree_create` can keep a downloaded Git LFS object in `<git dir>/lfs/objects` while the checkout still runs. ([#1114](https://github.com/schubydoo/claustrum/pull/1114))
- On Linux and macOS a failed or stopped checkout of `git.worktree_create` in the state `shadow` keeps its downloaded Git LFS objects by a hard link on the same file system when the disk has the space. ([#1087](https://github.com/schubydoo/claustrum/pull/1087))
- A Git LFS keep of `git.worktree_create` during the checkout stops at the exit of git, so only the keep after the checkout copies the object. ([#1136](https://github.com/schubydoo/claustrum/pull/1136))
- On Linux and macOS `git.worktree_create` answers `worktree_lfs_not_kept` when its `timeoutMs` expires after Git LFS downloads began and a link or too little room keeps a downloaded file out. Its text after long Git LFS copies names a link at the Git LFS folder or its objects folder. ([#1113](https://github.com/schubydoo/claustrum/pull/1113))
- After Git LFS downloads, a deadline of `git.worktree_create` with a file that cannot be kept answers `timeout` when the private store has no `incomplete` entry. ([#1136](https://github.com/schubydoo/claustrum/pull/1136))
- A failed Git LFS seed copy of `git.worktree_create` removes its partial object at once, and a full disk then gets the space note. ([#1094](https://github.com/schubydoo/claustrum/pull/1094))
- The Git LFS seed of `git.worktree_create` ends at the first copy left out for the space, so no later object gets a shard folder. ([#1136](https://github.com/schubydoo/claustrum/pull/1136))
- The `git.worktree_create` LFS seed reads an object with a second hard link in full and leaves out content that fails its oid. ([#1094](https://github.com/schubydoo/claustrum/pull/1094))
- A stopped Git LFS seed copy of `git.worktree_create` that cannot remove its file now answers `worktree_add_failed` with the text of a damaged private folder. ([#1145](https://github.com/schubydoo/claustrum/pull/1145))
- A Git LFS seed copy of `git.worktree_create` needs the object size plus the larger of 1 GiB and a tenth of the size free. ([#1094](https://github.com/schubydoo/claustrum/pull/1094))
- On Linux and macOS `git.worktree_create` makes a missing shard folder of `<git dir>/lfs/objects` with mode 0777 less the umask, not a fixed 0755. ([#1106](https://github.com/schubydoo/claustrum/pull/1106))
- The plain start, failed-start, exit and streaming lines of a child in the daemon log cut a process id of more than 8 bytes to 8 bytes and an ellipsis. ([#1068](https://github.com/schubydoo/claustrum/pull/1068))
- On macOS a refused `launcherCheck` of `launcher.resolve` logs no line when its reason repeats the last answer, until a resolve with no `launcherCheck` comes between. ([#1132](https://github.com/schubydoo/claustrum/pull/1132))
- On macOS a launcherCheck is refused with a new text: "This launcher can't be used on a macOS host: an access-control list there can let another account change it unseen. Use a Linux host." ([#1057](https://github.com/schubydoo/claustrum/pull/1057))
- On macOS a `launcher.resolve` refusal of the managed launcher adds `fault` `missing` for a launcher that is missing or cannot run and `not_absolute` for a bare name. ([#1132](https://github.com/schubydoo/claustrum/pull/1132))
- On Linux a git.worktree_create with worktreeRoot fails with mkdir_failed when the close of the new .claude-managed-worktrees marker fails. ([#1075](https://github.com/schubydoo/claustrum/pull/1075))
- With `"shadowDirOff": true` the checkout of `git.worktree_create` puts its index in a temporary folder named `claude-ssh-checkout-<n>`. ([#1092](https://github.com/schubydoo/claustrum/pull/1092))
- The peer check names a caller by its pid in the log line of a refusal for too many open files. ([#1069](https://github.com/schubydoo/claustrum/pull/1069))
- With `CLAUDE_SSH_PEER_CHECK=1` and no namespaces to compare, the daemon logs `[Server] found no namespaces to compare: cannot tell callers in a sandbox from others, serving all` at start. ([#1128](https://github.com/schubydoo/claustrum/pull/1128))
- The peer check polls the pidfd of a caller again after `EINTR`, and the log line of a failed poll names the caller by its pid. ([#1117](https://github.com/schubydoo/claustrum/pull/1117))
- With `CLAUDE_SSH_PEER_CHECK=1` on Linux, the first good read of the own namespaces after a failed one logs `[Server] serving only callers in ...`. ([#1139](https://github.com/schubydoo/claustrum/pull/1139))
- In `plugins.prune` a young plugin folder of the root of this install that `keep` names counts in `kept`, not in `young`. ([#1062](https://github.com/schubydoo/claustrum/pull/1062))
- With `CLAUDE_SSH_PEER_CHECK=1` on Linux, a failed start naming holds the `files.realpath` start line until a later read names the daemon, and Windows logs that line at start. ([#1144](https://github.com/schubydoo/claustrum/pull/1144))
- A `linkBound` process that another open connection reattached no longer gets its unattended end, and the unattended and lost temp folder lines cut a long id. ([#1082](https://github.com/schubydoo/claustrum/pull/1082))
- A plain file in place of the record folder of session folders now logs `it is not a folder` as the cause of the failed write. ([#1096](https://github.com/schubydoo/claustrum/pull/1096))
- The relative worktreePath refusal of git.worktree_create and git.worktree_remove puts the path in backticks, and a remove of a gone worktree puts a trust refusal after a colon with no retry. ([#1088](https://github.com/schubydoo/claustrum/pull/1088))
- On Linux `launcher.resolve` with a `launcherCheck` and no `path` answers unusable with the fault `not_absolute`, not the policy answer. ([#1062](https://github.com/schubydoo/claustrum/pull/1062))
- On Linux and macOS, after a link to a copy replaces `.git` right after the git-dir answer, the `--git-dir=` calls of `git.worktree_create` name a git-shadow folder of the new git directory. ([#1105](https://github.com/schubydoo/claustrum/pull/1105))
- The settle call of `git.worktree_create` in the state `shadow` names the private Git LFS store of the checkout. ([#1094](https://github.com/schubydoo/claustrum/pull/1094))
- On Linux and macOS the failure line of the login-shell PATH read says that programs keep the last PATH that was read, or sshd's if none was, also before a good read. ([#1082](https://github.com/schubydoo/claustrum/pull/1082))
- On Linux and macOS a child that `server.shutdown` ends no longer logs its exit line, also when the end of its lost temp folder still runs. ([#1082](https://github.com/schubydoo/claustrum/pull/1082))
- `process.spawn` refuses an id that a `process.kill` gave up during its start, and kills the child that it started. ([#1112](https://github.com/schubydoo/claustrum/pull/1112))
- On Linux a `process.spawn` launcher refusal with no `launcherCheck` now carries `launcherFault` in its `data`: `missing` for a missing launcher and `not_absolute` for an empty one. ([#1062](https://github.com/schubydoo/claustrum/pull/1062))
- The staged add of `git.worktree_create` gives its copy the modes of the reference on Linux, copies no entry `HEAD` over 4096 bytes, writes an empty `gitdir` for one it cannot read and refuses more than 4096 worktrees, and the settings copy writes a `HEAD` copy with mode 000, no bytes or an empty folder again. ([#1095](https://github.com/schubydoo/claustrum/pull/1095))
- In a staged `git.worktree_create` git makes the folder `leaf` of `.s<n>` itself, so it gets the mode of a new folder under the umask. ([#1099](https://github.com/schubydoo/claustrum/pull/1099))
- In the state `shadow` on Linux and macOS, a `git.worktree_create` that removed a stale registration of its leaf, or kept one for its `locked` file, runs the `rev-parse --show-toplevel` pair before the add, or before the locked refusal. ([#1092](https://github.com/schubydoo/claustrum/pull/1092))
- The exit frame says killedBy temp_root when a lost private temp folder ends a child that survived an earlier process.kill. ([#1120](https://github.com/schubydoo/claustrum/pull/1120))
- On Windows the refusal of a `worktreeRoot` in `git.worktree_create` puts the root in backticks, as the remove text does. ([#1068](https://github.com/schubydoo/claustrum/pull/1068))
- git.worktree_remove refuses, and the git.worktree_create rollbacks keep, a worktree folder that is or holds the home folder by folder identity, not only by path text. ([#1143](https://github.com/schubydoo/claustrum/pull/1143))
- In the state `shadow` on Linux and macOS, a `git.worktree_create` with a `worktreeRoot` and a commit id from `sourceBranch` asks git about the repository right after the add, and runs the three location calls again there. ([#1133](https://github.com/schubydoo/claustrum/pull/1133))
- Three git.worktree_create refusals of a worktreeRoot now show the root in backticks: inside a git checkout, leads into a session worktree, and a per-repository worktree directory. ([#1133](https://github.com/schubydoo/claustrum/pull/1133))
- In a git-shadow folder of mode `0300` on Linux and macOS, an empty request folder goes by one rmdir after the request. ([#1105](https://github.com/schubydoo/claustrum/pull/1105))

## 1.20.0 (2026-11-08)

[Compare with 1.19.0](https://github.com/schubydoo/claustrum/compare/v1.19.0...v1.20.0)

### Features

- On Linux and macOS, after a `server.adoptEnv` with no `"noLoginShell":true`, the next spawn reads the login-shell PATH again in the background. It reads at most once a minute and stops for the day after 24 good reads, and later spawns get the new PATH. ([#1017](https://github.com/schubydoo/claustrum/pull/1017))
- The new method `files.mkdir` makes one folder in an existing parent folder on Linux and macOS, and answers a code for each outcome. ([#1015](https://github.com/schubydoo/claustrum/pull/1015))
- `process.spawn` takes `gitRead` and runs a read-only git command of the Changes pane under the daemon's copy of the repository settings. ([#1008](https://github.com/schubydoo/claustrum/pull/1008))
- The pane's git of a `gitRead` spawn ends at a 120 s limit with `killedBy` `limit`, takes variable refs and paths, and `server.capabilities` lists `process.spawn.git_read`. ([#1013](https://github.com/schubydoo/claustrum/pull/1013))
- A `gitRead` spawn runs more commands of the Changes pane and refuses a ref with a control byte or over 4096 bytes. It tests its `cwd` before its shape and answers `-32008` in the git state `fallback-git`. ([#1019](https://github.com/schubydoo/claustrum/pull/1019))
- `process.spawn` and `launcher.resolve` take a `launcherCheck` that tests the launcher file on Linux, a spawn takes `launcherSuppliesCli`, and `server.capabilities` lists `launcher.supplies_cli`. ([#1014](https://github.com/schubydoo/claustrum/pull/1014))
- A new `server.adoptEnv` method sets the environment that new children start from, and `-bridge` sends it first when `CLAUDE_SSH_ADOPT_ENV` asks for it. ([#1016](https://github.com/schubydoo/claustrum/pull/1016))

### Fixes

- On Linux and macOS the end of a child removes its record only while the file still holds the written `start`. At a start, a `children` folder that cannot be opened logs one line. ([#1011](https://github.com/schubydoo/claustrum/pull/1011))
- The content check of git.worktree_create reads the commit and its trees through one long-running git cat-file, and its checked log line counts those that separate git runs read. ([#1009](https://github.com/schubydoo/claustrum/pull/1009))
- On Windows with no user excludes file, `git.status` passes `NUL` as `core.excludesFile`, as the reference does. With Git for Windows 2.55 the reply is then `-32603 "exit status 128"`, and D16 is retired. ([#1031](https://github.com/schubydoo/claustrum/pull/1031))
- The host cleaner ends an orphan group with its own CLAUDE_SSH_CHILD stamp and any CLAUDE_SSH_RUN_DIR entry of a run dir under its root. It sends the group SIGKILL of a gone leader only if a member is left after 3 s. ([#1012](https://github.com/schubydoo/claustrum/pull/1012))
- On Linux the launcher check gives the fault links to a launcher past 40 links or in a loop, and refuses one on FUSE or SMB with no digest. ([#1018](https://github.com/schubydoo/claustrum/pull/1018))
- plugins.prune gets new skip texts. It deletes nothing while it cannot rule out a sibling daemon whose run directory name is not 8 lowercase hex. A host-term name of another client id is the exception. ([#1010](https://github.com/schubydoo/claustrum/pull/1010))
- On Linux and macOS a session folder that a spawn names through a link also gets a record of its resolved path, with a link resolved before a `..`, also for a folder that does not exist yet. ([#1033](https://github.com/schubydoo/claustrum/pull/1033))
- In the state `shadow`, when git names another git directory for `baseRepo`, git.worktree_create asks once more. A right answer goes on, and a wrong one fails the create and leaves no worktree folder. ([#1033](https://github.com/schubydoo/claustrum/pull/1033))
- On Linux and macOS in the state `shadow`, git.worktree_create asks git about the repository after the add. After the add of a commit it asks before the content check. Answers that name another git directory, or a "not a git repository" answer, fail the create and roll it back. ([#1035](https://github.com/schubydoo/claustrum/pull/1035))
- In the state shadow, git.worktree_remove asks git for the git directory again when the answer names another repository. A second such answer refuses the remove with the disagree text, also with worktreeRoot, and nothing is deleted. ([#1032](https://github.com/schubydoo/claustrum/pull/1032))

## 1.19.0 (2026-11-06)

[Compare with 1.18.0](https://github.com/schubydoo/claustrum/compare/v1.18.0...v1.19.0)

### Features

- A .claude-managed-worktrees marker in a folder that also holds a .git no longer refuses a baseRepo below it on git.worktree_create and git.worktree_remove, and git.list_branches lists the branches of a path below it. ([#954](https://github.com/schubydoo/claustrum/pull/954))
- On Windows git.worktree_create makes a worktree through a junction at baseRepo or above it, and git.worktree_remove removes a live worktree there, as the reference does. ([#974](https://github.com/schubydoo/claustrum/pull/974))

### Fixes

- On Windows git.worktree_create and git.worktree_remove drop a name before .. in baseRepo by text, a junction, a missing name or a file, as the reference does. git.list_branches does the same in path, and lists the branches of a path through a junction. ([#973](https://github.com/schubydoo/claustrum/pull/973))
- On Linux and macOS git.worktree_create answers a checkout that failed before timeoutMs with its failure, not timeout. A child that holds the output of git past the deadline does not change that. ([#961](https://github.com/schubydoo/claustrum/pull/961))
- An unreadable commondir in a worktree entry gets a shorter reason in the git replies. ([#1000](https://github.com/schubydoo/claustrum/pull/1000))
- On Windows git.worktree_create completes a staged add whose staged worktree folder or its parent folder another process holds open, as the reference does. ([#972](https://github.com/schubydoo/claustrum/pull/972))
- git.worktree_create of a baseRepo that does not exist answers not_a_repo, also below a managed-worktrees marker or a .claude/worktrees folder, as the reference does on Linux and macOS. ([#966](https://github.com/schubydoo/claustrum/pull/966))
- On Windows git.worktree_create answers a staged worktree whose .git file names another entry with worktree_add_failed and the text of the reference. ([#948](https://github.com/schubydoo/claustrum/pull/948))
- On Linux and macOS, git.worktree_remove of a gone worktree answers success with the branch kept in four more cases, as the reference does. The other git methods answer "no repository" in two of them. ([#956](https://github.com/schubydoo/claustrum/pull/956))
- On Windows the five git methods refuse a `\\?\UNC\` path and a path on a missing share with the texts of the reference. ([#955](https://github.com/schubydoo/claustrum/pull/955))
- On Linux and macOS a process.kill with KILL in the exit drain of an ended child sends no group kill when a live process has its pid. ([#950](https://github.com/schubydoo/claustrum/pull/950))
- git.worktree_remove of a gone worktree gives a new refusal text when the daemon's GIT_CONFIG_COUNT is refused. ([#962](https://github.com/schubydoo/claustrum/pull/962))
- On Linux and macOS, git.worktree_remove deletes an existing worktree folder and succeeds under a daemon GIT_DIR at a missing path, also beside an unlocked .git folder. ([#981](https://github.com/schubydoo/claustrum/pull/981))
- git.worktree_create and git.worktree_remove put the path in backticks in their worktreeRoot shape and in-repo refusals, and the Windows remove refusal quotes it too. ([#965](https://github.com/schubydoo/claustrum/pull/965))
- git.worktree_remove of an existing worktree answers the commondir trust text, as the reference does, when the main repository holds a stray commondir with wrong content. ([#963](https://github.com/schubydoo/claustrum/pull/963))
- A failed start test of the settings copy keeps the inner empty lines and the blanks at line ends of the git error text. On Linux and macOS git.status and git.info on a FIFO or /dev/null outside a repository start no test. ([#986](https://github.com/schubydoo/claustrum/pull/986))
- The git start test goes on when the daemon ends its first `config --get helper.check` call on the copy after 30 seconds, so the state can be shadow. ([#994](https://github.com/schubydoo/claustrum/pull/994))
- On Windows the git methods no longer connect to a named pipe that a link at the config or at an included file names. The replies stay the same. ([#968](https://github.com/schubydoo/claustrum/pull/968))
- On Windows the git methods refuse an include that they reach through a junction below the repository. ([#970](https://github.com/schubydoo/claustrum/pull/970))
- On Windows the git methods answer an include of NUL or of a stream such as a/inc.cfg::$DATA with the "is outside" text. ([#967](https://github.com/schubydoo/claustrum/pull/967))
- On Windows a git-shadow folder with a deny entry gives the plain system text. There a disagree path keeps the form that git printed. A reftable junction refuses git.worktree_create there too, and git.worktree_remove answers success for a gone worktree where git finds no repository at a config path of 262 to 269 characters. ([#995](https://github.com/schubydoo/claustrum/pull/995))
- On Windows the git methods refuse a shallow file that is a symbolic link with the link text of the config, and open nothing through it. ([#985](https://github.com/schubydoo/claustrum/pull/985))
- On Windows the server.shutdown reply waits for the start of the connection close, at most 500 ms. ([#957](https://github.com/schubydoo/claustrum/pull/957))
- On Windows the stale registration step of git.worktree_create goes by the path, as the reference does after a junction takes the place of the git directory right before git names it. ([#958](https://github.com/schubydoo/claustrum/pull/958))

### Performance

- The git methods use less memory on a config listing that has too many settings or a name that is too long. ([#949](https://github.com/schubydoo/claustrum/pull/949))

## 1.18.0 (2026-11-05)

[Compare with 1.17.0](https://github.com/schubydoo/claustrum/compare/v1.17.0...v1.18.0)

### Features

- `server.capabilities` lists the new feature names of the reference: five on every system, and `process.spawn.cli_temp_root` on Linux and macOS. ([#915](https://github.com/schubydoo/claustrum/pull/915))
- On Linux a process.spawn with cliTempRoot gives Claude Code a private temp folder when its claude-<uid> entry is unfit, and the reply says why. ([#914](https://github.com/schubydoo/claustrum/pull/914))
- The managed launcher refuses a processWrapper or env.CLAUDE_CODE_PROCESS_WRAPPER value that is not a string as unusable, with a reason that names its kind. ([#907](https://github.com/schubydoo/claustrum/pull/907))
- On Linux the libc probe of -install runs /usr/bin/ldd with only LC_ALL=C and PATH=/usr/bin:/bin in its environment, never an ldd from the PATH of the operator. ([#906](https://github.com/schubydoo/claustrum/pull/906))
- A good git.worktree_create records the git directory of its repository as a session folder, and that record stays after git.worktree_remove. ([#927](https://github.com/schubydoo/claustrum/pull/927))
- A process.spawn of Claude Code fails and starts no child when its session folder holds the first daemon PATH entry and cannot be saved, and the next spawn tries the save again. ([#925](https://github.com/schubydoo/claustrum/pull/925))
- A process.spawn of a command named ccd-cli records its session folders, and so does a spawn with a launcher on Linux and macOS. A bare git with stream-json records none. ([#926](https://github.com/schubydoo/claustrum/pull/926))
- The git methods and a bare `git` spawn no longer start a git that PATH finds in a folder a Claude Code session works in. The request can turn this check off. ([#912](https://github.com/schubydoo/claustrum/pull/912))
- On Linux and macOS a shutdown sends SIGTERM to a stream-json child, and the group SIGKILL if it is still there after 1.5 s. The cleanup line says ended. ([#909](https://github.com/schubydoo/claustrum/pull/909))
- On Windows git.status, git.info and git.worktree_create refuse a repository path through a link to a network or device path, before any git call. ([#920](https://github.com/schubydoo/claustrum/pull/920))
- On Windows four git methods refuse an objects/info/alternates file with Windows line endings or too many object directories before their git calls on the repository. git.status also refuses more alternates shapes and GIT_ALTERNATE_OBJECT_DIRECTORIES, and git.status and git.info refuse a path behind 32 or more links. ([#910](https://github.com/schubydoo/claustrum/pull/910))
- git.worktree_create checks the config files of a new worktree against its commit after the checkout, and refuses and undoes the worktree with a worktree_verify code on a mismatch. ([#913](https://github.com/schubydoo/claustrum/pull/913))
- On Linux and macOS git.worktree_create refuses an executable file that lost its execute bit, and a committed link in a circle or through /proc or /dev/fd. ([#924](https://github.com/schubydoo/claustrum/pull/924))

### Fixes

- On Linux a killAndWait of a cliTempRoot child answers at its exit, also while the folder refresh hangs on a stuck mount. ([#934](https://github.com/schubydoo/claustrum/pull/934))
- On Linux a process.spawn with cliTempRoot reads CLAUDE_CODE_TMPDIR, TMPDIR, TMP and TEMP, skips a launched spawn and answers within 2 s. ([#921](https://github.com/schubydoo/claustrum/pull/921))
- git.worktree_create puts the path of its already exists refusal in backticks, and both worktree methods quote the root of their link-limit refusal. ([#923](https://github.com/schubydoo/claustrum/pull/923))
- `git.worktree_create` copies a large `info/sparse-checkout` of a new worktree, and refuses a broken `reftable` folder of a registration before the add. ([#943](https://github.com/schubydoo/claustrum/pull/943))
- On Linux and macOS git.worktree_create answers a registrations folder that it cannot search with an examine text, and its rollback deletes nothing there. ([#941](https://github.com/schubydoo/claustrum/pull/941))
- On Linux and macOS, `git.worktree_create` with `timeoutMs` answers a failed smudge filter in the checkout at once while a child of git holds only its stdout. ([#942](https://github.com/schubydoo/claustrum/pull/942))
- On Linux `files.stat`, `files.list` and `files.validate` try a path again after a link-loop error, up to 4 tries in all, about 10 ms apart. ([#936](https://github.com/schubydoo/claustrum/pull/936))
- On macOS the host cleaner now stops reading a daemon after an `lsof` run that it gave up on, so its pass ends after one 17 s wait for that daemon instead of three. ([#946](https://github.com/schubydoo/claustrum/pull/946))
- A -cli-url body cut before its final chunk names no total, and a tick that printed the full count adds no repeated progress line. ([#944](https://github.com/schubydoo/claustrum/pull/944))
- On Linux and macOS process.kill KILL after the child ended, before its exit frame, kills the group at once, so a process of its group that holds output ends. ([#933](https://github.com/schubydoo/claustrum/pull/933))
- On Linux the libc probe of -install runs /bin/ldd when /usr/bin/ldd is missing. ([#911](https://github.com/schubydoo/claustrum/pull/911))
- git.worktree_create, git.worktree_remove and git.list_branches refuse a baseRepo below a marker folder, or one whose path as sent lies below a marker. Two remove texts follow the reference on Linux and macOS. ([#940](https://github.com/schubydoo/claustrum/pull/940))
- `git.worktree_remove` with `worktreeRoot` refuses and deletes nothing when the configuration listing before its git-directory call fails for a reason other than a missing repository. ([#932](https://github.com/schubydoo/claustrum/pull/932))
- On Windows `git.worktree_remove` of a gone worktree keeps the registration behind a junction or a directory link at the registrations folder, and still deletes the branch. ([#939](https://github.com/schubydoo/claustrum/pull/939))
- `git.worktree_remove` deletes nothing after a `mktree` answer that is no tree. On Windows it deletes nothing for a worktree that exists behind a junction or a directory link at the registrations folder. ([#931](https://github.com/schubydoo/claustrum/pull/931))
- On macOS the registration folder of a new worktree gets the group write bit under umask 002, as the reference gives it. ([#945](https://github.com/schubydoo/claustrum/pull/945))
- `git.status` gives the status when `path` and `baseRepo` both name a linked worktree, in place of `isRepo` false. ([#935](https://github.com/schubydoo/claustrum/pull/935))
- On Windows git.worktree_create answers the texts of the reference when a junction takes the place of the git directory or of its worktrees folder at four swap points. ([#947](https://github.com/schubydoo/claustrum/pull/947))

## 1.17.0 (2026-11-02)

[Compare with 1.16.0](https://github.com/schubydoo/claustrum/compare/v1.16.0...v1.17.0)

### Features

- Each git call sets GIT_TRACE2, GIT_TRACE2_EVENT and GIT_TRACE2_PERF to 0. A call with GIT_NO_LAZY_FETCH=1 and an empty GIT_ASKPASS gets GIT_SSH_COMMAND=false, except a create or remove call with shadowDirOff that names no copy. That exception is measured on Linux. ([#810](https://github.com/schubydoo/claustrum/pull/810))
- On Linux and macOS, git.worktree_create refuses a new worktree whose .git file is gone after the checkout, with unsafe_path. The worktree folder goes, and the registration and the branch stay. ([#817](https://github.com/schubydoo/claustrum/pull/817))
- On Windows each git call that sets core.hooksPath passes `\\.\NUL`, and server.capabilities lists git.hooks_null_device after git.shadow_dir on every system. ([#807](https://github.com/schubydoo/claustrum/pull/807))
- `-install` prunes older CLI version files before the fetch of a cache miss, also when the install then fails. After a full disk it keeps one version file and reports the removes of that prune as `cliRemoved`. ([#808](https://github.com/schubydoo/claustrum/pull/808))
- A git.worktree_create with a settings copy starts ssh in its checkout through a door that refuses an odd Git LFS host or path. A repository's own core.sshCommand is never used there. ([#816](https://github.com/schubydoo/claustrum/pull/816))
- On Linux `plugins.prune` and the host cleaner reach a socket path over 107 bytes. A dead daemon there no longer stops the legacy sweep, and its old run dir can go. A long sibling that cannot be reached gives the limit text in place of `connect: invalid argument`. ([#815](https://github.com/schubydoo/claustrum/pull/815))
- On Linux and macOS `-serve`, `-bridge` and `-stop` work at a socket path over the limit of the system. A last element over that limit fails with its own text. ([#813](https://github.com/schubydoo/claustrum/pull/813))
- On Linux and macOS git.worktree_create in the state shadow stages the add in the daemon folder and moves the registration into the git directory, as on Windows. ([#814](https://github.com/schubydoo/claustrum/pull/814))
- On Linux and macOS a good git.worktree_create in the state shadow removes old `.claude-new-worktree-` entries of the git directory, as on Windows. ([#812](https://github.com/schubydoo/claustrum/pull/812))
- On Linux a spawn logs one line when it cannot read the start time of its child because no usable `/proc` exists. ([#811](https://github.com/schubydoo/claustrum/pull/811))

### Fixes

- The "is not inside the repository" refusal of git.worktree_create and git.worktree_remove shows the worktree path in backticks. ([#818](https://github.com/schubydoo/claustrum/pull/818))
- A create at a leaf that a registration still names is refused before the add, with its own text. The lock refusals of git.worktree_remove show the path in backticks and name a lock that an unfinished create left. ([#809](https://github.com/schubydoo/claustrum/pull/809))

## 1.16.0 (2026-11-01)

[Compare with 1.15.0](https://github.com/schubydoo/claustrum/compare/v1.15.0...v1.16.0)

### Features

- server.capabilities lists the method files.realpath and the features files.list.junctionsAsDirs, files.read.real and, on Linux and macOS, process.spawn.link_bound. ([#803](https://github.com/schubydoo/claustrum/pull/803))
- files.extract_tar answers alreadyComplete for a plugin folder that has its .synced marker, skips archive entries named like .synced, and removes .synced before the wipe and after a failed request. ([#797](https://github.com/schubydoo/claustrum/pull/797))
- files.list on Windows counts a link as a folder only if the link has the folder attribute, a junction only with junctionsAsDirs, and gives false for a share or a chain over 31 links. ([#796](https://github.com/schubydoo/claustrum/pull/796))
- Add the real member to the files.read result, which gives the real name of the file when the request has real set to true. ([#793](https://github.com/schubydoo/claustrum/pull/793))
- Add the files.realpath method, which resolves the links of a path and can name a missing last entry. ([#789](https://github.com/schubydoo/claustrum/pull/789))
- `process.spawn` takes `linkBound`, which binds the process to its connection and ends it after a set time once that connection is gone. ([#792](https://github.com/schubydoo/claustrum/pull/792))
- `git.worktree_create` in the state `shadow` runs `git diff-files` after the checkout, and when files read as changed the reply comes no sooner than 1.1 s after the checkout. ([#788](https://github.com/schubydoo/claustrum/pull/788))

### Fixes

- The SSH agent hand-off drops a path that is not a socket with no connect and reuses a live answer for 10 minutes while the socket file is unchanged. ([#791](https://github.com/schubydoo/claustrum/pull/791))
- With no core.excludesFile set, each git call looks up the default excludes file again, so a file made or removed while the daemon runs takes effect. ([#787](https://github.com/schubydoo/claustrum/pull/787))
- On Windows files.extract_tar removes an empty destDir folder or a regular file at destDir that the daemon has no permission to read, then extracts. ([#802](https://github.com/schubydoo/claustrum/pull/802))
- The stray `commondir` refusals of the git methods no longer quote the file content or the operation and path of the OS error, and a git directory path that is too long gives, on Linux, the "could not be examined" refusal. ([#786](https://github.com/schubydoo/claustrum/pull/786))
- The timeoutMs deadline of git.worktree_create now starts before the first git call, not at the add, which moves the stop of the settle call. ([#805](https://github.com/schubydoo/claustrum/pull/805))
- The settle wait of git.worktree_create is 2.2 s after a whole-second .git time, and it ends with the request. git.info, git.status, git.list_branches and git.worktree_create answer no repository for a git directory that the daemon cannot search, named by a .git file or by GIT_DIR, unless the daemon sets GIT_COMMON_DIR. The hung agent-socket log line starts "A check of". ([#799](https://github.com/schubydoo/claustrum/pull/799))
- On Linux and macOS a child no longer inherits a CLAUDE_CODE_TMPDIR, TMPDIR, TMP or TEMP whose folder cannot take a file. A missing folder is tested in its nearest existing parent, and the daemon logs one line for each drop. ([#790](https://github.com/schubydoo/claustrum/pull/790))
- A connection that closes without a byte no longer logs the "never showed the token" line or raises its count. ([#784](https://github.com/schubydoo/claustrum/pull/784))
- On Windows a link to a mapped network drive or a \\?\UNC\ path is no folder in files.list, and files.realpath answers no_usable_name for it. files.realpath also removes a .. inside a link target by text. ([#801](https://github.com/schubydoo/claustrum/pull/801))

## 1.15.0 (2026-10-30)

[Compare with 1.14.0](https://github.com/schubydoo/claustrum/compare/v1.14.0...v1.15.0)

### Features

- `server.capabilities` now lists `process.kill.farewell`, `files.list.includeDotNames`, `process.spawn.failure_reason` and `server.line_end`, and on Windows with jobs on it adds `process.spawn.job` last. ([#779](https://github.com/schubydoo/claustrum/pull/779))
- `files.list` now takes an optional `includeDotNames` member, and with `true` it lists the names that start with a dot in the usual order. ([#771](https://github.com/schubydoo/claustrum/pull/771))
- The git calls outside a repository now start from the cleaned environment and run in one folder, the version run drops the `GIT_` names that point at a repository, the probe stores no unknown answer, and the excludes lookup follows `XDG_CONFIG_HOME` and the home folder. ([#757](https://github.com/schubydoo/claustrum/pull/757))
- The environment filter of the git calls drops an entry with no `=`, the pathspec variables, relative home and certificate paths, relative Kerberos files and relative program names, keeps more list variables absolute, and counts a UNC path as absolute on Windows. A `~` include path of the repository config now takes `HOME` on Linux and macOS. ([#749](https://github.com/schubydoo/claustrum/pull/749))
- The git-directory trust check now needs search access to `objects` and `refs` on Linux and macOS for a daemon that is not root, reads a `commondir` file as git does (only trailing CR and LF go, and a NUL ends the value), and names a damaged repository or an account that cannot open it in its refusal texts. ([#773](https://github.com/schubydoo/claustrum/pull/773))
- `process.kill` and `process.killAndWait` take a `farewell` for the stdin of the child and a `graceMs` before the signal, and their replies end with a `farewellEnd` member. ([#775](https://github.com/schubydoo/claustrum/pull/775))
- Every reply line and stream frame line now ends with an `end` member that holds the byte count of the line before it (`len`) and the bytes sent on the connection before it (`at`). ([#767](https://github.com/schubydoo/claustrum/pull/767))
- On Linux and macOS the daemon now reads the login-shell `PATH` in the background at its start, unless `CLAUDE_SSH_NO_LOGIN_PATH_WARM=1`. A spawn waits for that read at most 4 s, and a later spawn tries a failed read again after 30 s and then after longer pauses. A spawn with `"disableShellAgentSocket":true` and the shutdown end a read that still runs. The read uses a fresh sentinel, caps the shell output and logs byte counts instead of shell output, as does the SSH agent hand-off. That hand-off runs no login shell while the read runs. On Windows the daemon now takes its own `PATH` at its start and removes that variable too (not measured against the reference). ([#777](https://github.com/schubydoo/claustrum/pull/777))
- On Linux and macOS, after the repository check exits 128 and its second run exits 0, the daemon runs the check a third time with no config of the user or the system. If that run works, the reply is `git could not check this repository on the remote machine` with the text of the first check and a hint to fix that setting. The third run ends 30 seconds after the second run started, and a bare repository gets no third run. On Linux and macOS a git directory that fails the git-directory test right after a good check now gets the "no repository" answer. ([#776](https://github.com/schubydoo/claustrum/pull/776))
- `process.stdin` with `attach` answers `Process not found`, and `process.reattach` with a non-empty `proof` answers the zero result, as the reference does for a process without a terminal. ([#751](https://github.com/schubydoo/claustrum/pull/751))
- A refused `process.spawn` start now carries an error `data` member `{"reason":"..."}` with `cwd_missing`, `cwd_unusable`, `launcher`, `not_found`, `not_executable` or `other`. ([#769](https://github.com/schubydoo/claustrum/pull/769))
- On Windows each spawned child now runs in a job. So `process.kill`, `process.killAndWait`, `server.shutdown` and the exit of the child end the child and the processes in its job at once. `CLAUDE_SSH_NO_JOBS=1` turns the jobs off, and the daemon removes that variable from its own environment on all systems, so no child gets the daemon value. ([#778](https://github.com/schubydoo/claustrum/pull/778))

### Fixes

- On Linux and macOS, if the stdout of `-bridge` is closed and the daemon sends another frame, the bridge exits with code 0 and is not killed by SIGPIPE. ([#772](https://github.com/schubydoo/claustrum/pull/772))
- The walk that finds the git directory of a folder now reads a `.git` file with a strict parse. The file must start with `gitdir: ` with one blank. Trailing CRs and LFs go, other trailing white space stays, and then a NUL ends the path. A path that the NUL makes empty names the folder itself. Any other `.git` file means no repository. `git.worktree_remove` now deletes what the reference deletes on Linux for a NUL or a blank in that file. ([#755](https://github.com/schubydoo/claustrum/pull/755))
- The repository owner probe now passes `-c core.fsmonitor=` with an empty value instead of `core.fsmonitor=false`, as the reference does on Windows. Every hardened git call passes the same empty value. ([#750](https://github.com/schubydoo/claustrum/pull/750))
- On Linux and macOS, `process.kill` answers `-32603` with the system error, such as `operation not permitted`, when the system refuses the signal, and that child gets no `killedBy` at its later exit. `process.killAndWait` logs a refused first signal and a refused group kill, and a child that still runs 7 s after its `SIGKILL`. ([#780](https://github.com/schubydoo/claustrum/pull/780))
- The `ldd --version` libc probe of `-install` now runs in the folder `/` on Linux, with the same environment and time limits. ([#747](https://github.com/schubydoo/claustrum/pull/747))
- The daemon log gets connection lines of its own. A connection that never shows the token logs no New connection line and a counted close line. Refusals and parse errors log by count. The address and the write and scan error texts are quoted. The exit line names this daemon as the one that asked the child to end. ([#753](https://github.com/schubydoo/claustrum/pull/753))
- After git exits 128 on the repository check, the daemon runs the check once more with `GIT_DIR` set to its `.probe` folder, as the reference does. If that run exits 0, the method gives its "no repository" answer. If it fails or runs past 30 seconds, the reply is `git could not check this repository on the remote machine` with the text of the first check. `git.info` now runs this check on a folder whose `.git` file names a gone path. A failed config listing that names a git directory, as in a folder with no repository, now gets the hooks refusal after a `git version` call. Without such a name, the daemon's own search for a git directory gives the "no repository" answer, in any language of git. ([#759](https://github.com/schubydoo/claustrum/pull/759))
- Before each uncached call about a repository, the daemon now cleans its own `.probe` folder. It removes leftover git entries and replaces a folder at `HEAD`. A `.probe` folder that cannot be prepared now refuses the request with no git call. The reference does both on Linux for the entries and the refusal that were measured. ([#756](https://github.com/schubydoo/claustrum/pull/756))
- `plugins.prune` now gives the skip answer when the clientId folder of the socket is not 8 lowercase hexadecimal characters. It then deletes nothing, and `root` is `""` and `minAgeDays` is `0`. The 8-hex rule is claustrum's own, not measured. ([#783](https://github.com/schubydoo/claustrum/pull/783))
- The daemon now closes a connection when the write of its `-32001` or `-32700` reply fails, as the reference does. A failed write of any other reply keeps the connection. ([#752](https://github.com/schubydoo/claustrum/pull/752))
- The shutdown now labels a child whose kill still waits as `shutdown` in the exit log line, as the reference does on Linux, and in `killedBy`. Before, the label stayed `client`. A plain `process.kill` keeps `client`. ([#760](https://github.com/schubydoo/claustrum/pull/760))
- On Windows a daemon that is killed hard now ends the processes in the job of each child, and with `-keep-children` they stay alive. ([#781](https://github.com/schubydoo/claustrum/pull/781))

## 1.14.0 (2026-10-23)

[Compare with 1.13.0](https://github.com/schubydoo/claustrum/compare/v1.13.0...v1.14.0)

### Features

- `server.capabilities` now reports the `peerCheck` state and the `server.peer_check` feature. With `CLAUDE_SSH_PEER_CHECK=1` on Linux the daemon answers `"peerCheck":"on"` with a `peerCheckBy` member, and refuses a caller in other namespaces with a `-32006` frame. macOS and Windows answer `"unavailable"` and serve every caller. No child of the daemon gets the variable. ([#502](https://github.com/schubydoo/claustrum/pull/502))
- `files.extract_tar` now gives a file with the owner's execute bit mode `0700` on Linux and macOS, also refuses the home folder by another spelling such as a link, refuses a name that leaves `destDir` and comes back, and uses the reference error texts. `server.capabilities` lists `files.extract_tar.execBit`. ([#504](https://github.com/schubydoo/claustrum/pull/504))
- The git methods now refuse a repository config that the daemon does not accept, such as a format version other than 0 or 1, a config file over 8 MiB, or a broken `config.worktree` with `extensions.worktreeConfig` on. `"shadowDirOff":true` turns this off. ([#512](https://github.com/schubydoo/claustrum/pull/512))
- The git methods now run git on the daemon's own copy of a repository's git settings, as the reference does. `git.info` reports the state in `settingsControl`, `server.capabilities` lists `git.shadow_dir`, and `"shadowDirOff":true` turns the copy off for that request and for git requests that start while it runs. A git method that cannot use a repository answers one of three new texts, and `git.info` answers `isRepo:false` with no git in `PATH`. The daemon removes the copy folders of daemons that are gone. ([#518](https://github.com/schubydoo/claustrum/pull/518))
- The git calls of `git.list_branches`, `git.info`, `git.status` and `git.worktree_create` now stop at the reference time limits, most after 2 minutes, and wait for git's output as the reference does. `-git-timeout` and its `claustrum.conf` key are ignored, and either one logs one warning. ([#559](https://github.com/schubydoo/claustrum/pull/559))
- `git.info` now takes its root from repository discovery, also through a junction on Windows, and `server.capabilities` lists `git.info.discovered_root`. `git.status` reports worktree and submodule entries as the reference does, and refuses index files over 2 GiB in total on a linked worktree. ([#450](https://github.com/schubydoo/claustrum/pull/450))
- On Windows the daemon now starts outside the job of its SSH session, a kill ends only the direct child, and `-keep-children` works. `process.killAndWait` answers `escalated:true` after 5 s when descendants hold the pipes of a killed child. ([#454](https://github.com/schubydoo/claustrum/pull/454))
- `-install` now follows the reference: it stops `<cli> --version` at 30 s (120 s after an install), prunes only old CLI version files, removes `.zst.part` files older than 7 days, and keeps the `-cli-zst` blob after a failure before the new CLI is in place. On Windows it uses the default CLI folder and `<version>.exe`. `-cli-probe-timeout` is ignored. ([#451](https://github.com/schubydoo/claustrum/pull/451))
- On Linux and macOS a daemon that started while another process held `daemon.lock` now tries the lock again every 30 s, and writes its owner record and logs one line when it gets the lock. ([#552](https://github.com/schubydoo/claustrum/pull/552))
- Adds the managed launcher: `launcher.resolve`, the `launcher` param of `process.spawn` with a child environment strip, and launcher runs of `-install` and `-probe-cli` with `CLAUDE_SSH_MANAGED_LAUNCHER=1`. There `-install` on Linux replaces a cached CLI file that is no program. ([#448](https://github.com/schubydoo/claustrum/pull/448))
- On Linux and macOS a daemon with no authenticated request other than `server.capabilities` for 30 days, and no client connected, now shuts down. On Windows the daemon no longer exits when its socket file is gone. ([#545](https://github.com/schubydoo/claustrum/pull/545))
- `git.worktree_remove` and a `git.worktree_create` rollback now keep a branch that holds commits no other branch or remote-tracking ref reaches, and answer `"branchKept":true`. ([#446](https://github.com/schubydoo/claustrum/pull/446))
- `git.worktree_create` now answers `errorCode` `repository_only_filter` for a git filter that only the repository's own config defines. With the settings copy it follows the reference rules for git-lfs filters and refuses more than 64 filters. `"shadowDirOff":true` turns the refusal off. ([#508](https://github.com/schubydoo/claustrum/pull/508))

### Fixes

- On Linux and macOS a daemon start now ends children that a launcher started, the daemon records and marks children on every socket shape, and a child's record goes when it ends. A session supersede ends the old process before the new one starts. A `process.spawn` error for a bad `cwd` names the command. ([#453](https://github.com/schubydoo/claustrum/pull/453))
- `-install` now replaces a regular file, a symlink to a regular file or a FIFO at the `-cli-dir` path, and removes a regular file named `ccd-cli-version` beside the cli-dir. On Linux and macOS it makes the folders of `-cli-dir` as given, so `D/sub/..` makes `D/sub`. ([#616](https://github.com/schubydoo/claustrum/pull/616))
- `-install -cli-keep 0` now prunes every older version file, and a negative `-cli-keep` counts as 0. ([#480](https://github.com/schubydoo/claustrum/pull/480))
- On Linux and macOS `git.worktree_create` now rolls back and answers a text that ends in `; retry` when the new registration names another path and git cannot report the top folder of the worktree. ([#534](https://github.com/schubydoo/claustrum/pull/534))
- The git methods now drop the daemon's `GIT_CONFIG` and `GIT_CONFIG_PARAMETERS` from repository git calls and refuse a malformed `GIT_CONFIG_COUNT`. `git.status` answers `isRepo:false` for a `baseRepo` that does not resolve, such as `<dir>/missing/..`, and `git.list_branches` does so for such a `path`. ([#441](https://github.com/schubydoo/claustrum/pull/441))
- If the `-serve` launcher cannot rotate `remote-server.log`, it truncates its own log, as the reference does. Any link other than its own link to its own file, a FIFO, and on Linux and macOS another user's file, fail the start (D8). On Windows a second daemon truncates the held log. ([#574](https://github.com/schubydoo/claustrum/pull/574))
- `files.extract_tar` now answers `tar read: <text>` for an entry that cannot be read (it was `gzip: <text>`) and `write <entry>: <text>` for a file whose content cannot be copied. ([#501](https://github.com/schubydoo/claustrum/pull/501))
- On Windows `files.extract_tar` now refuses a `\\?\` `destDir` whose last name ends in a dot or a space. ([#507](https://github.com/schubydoo/claustrum/pull/507))
- `files.read` now refuses a FIFO, a device or a pipe with `-32602 files.read: not a regular file`. The null device still reads on Linux and macOS. `-files-read-regular-only` and its `claustrum.conf` key are ignored and log one warning. ([#503](https://github.com/schubydoo/claustrum/pull/503))
- `git.worktree_create` now creates a long tree path on Windows, gives a new worktree absolute paths where the user's git config asks for relative ones, and its failure texts no longer start with git's graft-file hint. ([#513](https://github.com/schubydoo/claustrum/pull/513))
- Most git calls now keep only the absolute entries of the daemon's `PATH`, `GIT_EXEC_PATH` and library-path variables, keep the entries of `LD_PRELOAD` and `LD_AUDIT` that are absolute or hold no separator, and drop a `GIT_SSH` that names a relative path. A loader line on stderr no longer changes `branch` or fails a create. ([#549](https://github.com/schubydoo/claustrum/pull/549))
- On Linux and macOS a remove of an existing worktree deletes nothing behind a linked `.git/worktrees`, and the remove of a gone one there deletes its branch. A create refuses a linked or unlistable `.git/worktrees`. ([#539](https://github.com/schubydoo/claustrum/pull/539))
- The host cleaner no longer ends stranded daemons, and it keeps a run folder and sends no signal when it cannot read the lock state, through `/proc/locks` on Linux or `lsof` on macOS. Its log prefix changes from `[process.HostClean]` to `[hostclean]`. ([#434](https://github.com/schubydoo/claustrum/pull/434))
- The copy of ignored files of `git.worktree_create` never writes over a file, or through a link, that the checkout made. ([#527](https://github.com/schubydoo/claustrum/pull/527))
- `-install` now accepts a `-cli-version` that starts with `.blob-`. A download that is no zstd archive gets the decoder text, a rename error has the `rename: ` prefix, and on Windows a denied rename is tried again. ([#558](https://github.com/schubydoo/claustrum/pull/558))
- A daemon take-over now follows the reference. The `-serve` launcher waits up to 12 s and exits 0 only after a connect works. On Linux and macOS an old daemon no longer removes the new daemon's socket, and on Windows it no longer removes the new `daemon.token`. ([#553](https://github.com/schubydoo/claustrum/pull/553))
- On macOS the host cleaner now removes an idle run folder whose unheld `daemon.lock` holds no valid record. ([#474](https://github.com/schubydoo/claustrum/pull/474))
- A `process.spawn` child whose start returns after a shutdown began is ended at once and gets no reply, also with `-keep-children`. A shutdown leaves no temp record file. ([#547](https://github.com/schubydoo/claustrum/pull/547))
- A method now ignores a member that another method of its namespace reads, whatever its type, and `plugins.prune` with no `params` member answers `-32602`. ([#568](https://github.com/schubydoo/claustrum/pull/568))
- `process.stdin` now queues bytes after the child closed its input, until the queue is full. A write with no bytes at `offset` equal to `applied` answers `"duplicate": true`. A `process.reattach` from a new connection sends its stored frames before any live frame. ([#624](https://github.com/schubydoo/claustrum/pull/624))
- On Linux a starting daemon keeps the record of a child it cannot inspect and sends it no signal. On Linux and macOS a daemon without the run-folder lock reaps and records nothing, a failed socket chmod ends the start, and `process.killAndWait` sends the group `SIGKILL` when the grace runs out. ([#530](https://github.com/schubydoo/claustrum/pull/530))
- On Linux the `-serve` launcher now exits 1 with `claustrum: locate self: <error>` before it makes any file when it cannot locate its own binary. ([#621](https://github.com/schubydoo/claustrum/pull/621))
- When `process.spawn` looks for a session to supersede, it reads the argument after a bare `--session-id` or `--resume` as its value and no longer reads it again as a flag. ([#528](https://github.com/schubydoo/claustrum/pull/528))
- `git.worktree_create` now looks for a stale registration in the common git directory, so a create with a separate git directory or in a submodule succeeds over a stale entry. On Windows a locked entry stays, and so do two stale entries. ([#626](https://github.com/schubydoo/claustrum/pull/626))
- On Linux and macOS `-stop` now waits up to 3 s for `daemon.lock` and then signals a daemon that still holds it. The `server.shutdown` reply no longer waits for the close of the connections, so it can reach the client. ([#562](https://github.com/schubydoo/claustrum/pull/562))
- On Windows a `process.spawn` child now gets the daemon's path under the name `PATH`. ([#465](https://github.com/schubydoo/claustrum/pull/465))
- On Windows `git.worktree_create` now stages the new registration and moves it into place as the reference does, and tries a held rename again for 2 s. Without `"shadowDirOff":true` the git methods refuse a junction or a directory link at `.git`. With it, a create refuses one at `.git\worktrees`. ([#557](https://github.com/schubydoo/claustrum/pull/557))
- On Windows `git.worktree_create` now also removes an old registration of the path that differs only in letter case, and keeps it when the path that its record names exists (D27). ([#563](https://github.com/schubydoo/claustrum/pull/563))
- On Linux and macOS `git.worktree_create` now checks the new worktree before the checkout. On every system it copies `config.worktree`, writes the index as a new file, rolls back more failures, and removes a stale registration only when it is the one unlocked stale entry. It keeps a replaced registration folder (D24). ([#483](https://github.com/schubydoo/claustrum/pull/483))
- With `worktreeRoot`, the worktree methods now refuse unsafe locations and delete nothing there: the file system root, reserved names, repository folders, long link chains, and a relative or missing `baseRepo`. On Linux and macOS create also refuses a root below a folder that a user other than you or root owns, or that a group other than your own private group, or every user, can write without the sticky bit. ([#538](https://github.com/schubydoo/claustrum/pull/538))
- On Linux and macOS `git.worktree_remove` now refuses an unreadable or unsearchable folder from `worktreeRoot` down, or below `baseRepo`, and deletes nothing there. ([#473](https://github.com/schubydoo/claustrum/pull/473))
- If its first listing of the configuration fails, `git.worktree_remove` with no `worktreeRoot` and an existing worktree folder now lists it again. If the second listing fails too, the reply quotes its text after the words of the lock check. ([#627](https://github.com/schubydoo/claustrum/pull/627))
- `git.worktree_remove` now deletes the worktree and its registration itself, as the reference does, and refuses a link or a file at the worktree path, a locked worktree (D22) and a junction on the path on Windows (D19). On Windows a create whose path crosses a junction between `baseRepo` and the leaf answers `failed to create parent directory: <path> is not a directory` and creates nothing. ([#433](https://github.com/schubydoo/claustrum/pull/433))

## 1.13.0 (2026-09-28)

[Compare with 1.12.0](https://github.com/schubydoo/claustrum/compare/v1.12.0...v1.13.0)

### Features

- Every `git.*` method now checks the repository's git directory before git runs and refuses one that is not laid out as git writes it, as reference build `f6010b97` does. ([#424](https://github.com/schubydoo/claustrum/pull/424))
- `git.worktree_create` now matches reference build `f6010b97`: it can start from `origin/<sourceBranch>`, rolls back on a failed checkout or a timeout, and quotes git errors the same way. ([#419](https://github.com/schubydoo/claustrum/pull/419))
- On Linux and macOS, `process.spawn` now passes the login shell's `SSH_AUTH_SOCK` to a child that has none, as reference build `f6010b97` does. The new `disableShellAgentSocket` param turns this off. ([#410](https://github.com/schubydoo/claustrum/pull/410))
- `git.worktree_create` now copies `.worktreeinclude` and `.claude/` files the way reference build `f6010b97` does, including its directory scan and its batching of long git calls. ([#420](https://github.com/schubydoo/claustrum/pull/420))

### Fixes

- A client that closes right after a bad line now gets its parse or auth error, and `-bridge` keeps relaying replies after stdin closes. ([#416](https://github.com/schubydoo/claustrum/pull/416))
- `-install` now matches the reference: its temp sweep spares entries under 10 minutes old, the prune ignores them, the `ldd` probe stops at 5 s, `-cli-url` creates the cli-dir before downloading, and checksums compare case-sensitively. `-libc-probe-timeout` is deprecated. ([#427](https://github.com/schubydoo/claustrum/pull/427))
- `-stop` now prints its outcome and, on Linux and macOS, stops a live daemon that holds the socket's lock, as reference build `f6010b97` does. ([#417](https://github.com/schubydoo/claustrum/pull/417))
- Without `worktreeRoot`, `git.worktree_remove` no longer deletes `worktreePath` when `baseRepo` holds no git repository. It answers an error instead, as reference build `f6010b97` does. ([#411](https://github.com/schubydoo/claustrum/pull/411))

## 1.12.0 (2026-09-18)

[Compare with 1.11.1](https://github.com/schubydoo/claustrum/compare/v1.11.1...v1.12.0)

### Features

- On darwin the daemon now records each spawned child to `<runDir>/children/<pid>.json`, which was linux-only before. It uses the darwin identity from reference build `19f30c46`: the node is the boot-session UUID, the host is the machine hostname, and the start-times are the process start as a UTC ANSIC timestamp. The on-disk record format stays byte-identical to linux, validated against the reference on a macOS VM. ([#367](https://github.com/schubydoo/claustrum/pull/367))
- Under a run-shaped socket the daemon now records each spawned child to `<runDir>/children/<pid>.json`, matching reference build `19f30c46`. ([#361](https://github.com/schubydoo/claustrum/pull/361))
- On darwin the daemon now launches `process.spawn` children under a run-shaped socket through the exec-child trampoline, which was linux-only before. The trampoline stamps `CLAUDE_SSH_CHILD=<pid>:<start>` and `CLAUDE_SSH_RUN_DIR` on the child, matching reference build `19f30c46`. The darwin start-time token is the process start as a UTC ANSIC timestamp, so it matches the child registry record. This is off-wire and was validated on a macOS VM. ([#368](https://github.com/schubydoo/claustrum/pull/368))
- On linux, claustrum now launches `process.spawn` children under a `run/<clientId>/` socket through the exec-child self-re-exec trampoline of reference build `19f30c46`. The trampoline stamps `CLAUDE_SSH_CHILD=<pid>:<startTicks>` and `CLAUDE_SSH_RUN_DIR` on the child as a stable, pid-reuse-safe identity in its environment. It holds the Go-runtime env across the re-exec. The change is off-wire (no JSON-RPC frame changes). The `-32603 fork/exec` error frame for a missing or non-executable command stays unchanged through the exec-error pipe of the trampoline. The child-marker set and format were verified against the reference on a VM. ([#359](https://github.com/schubydoo/claustrum/pull/359))
- At startup the daemon now runs a periodic host cleaner. It ends stranded sibling daemons and orphaned Claude Code process groups under this install and tidies their stale run dirs. This reproduces reference build `19f30c46`'s host cleaner (off-wire), with simplifications. ([#364](https://github.com/schubydoo/claustrum/pull/364))
- The startup host cleaner now runs on darwin. It was linux-only before. On darwin it reads processes with sysctl kern.proc, and argv and environment with KERN_PROCARGS2. It reads open files, sockets and the run-dir lock with lsof, because darwin has no /proc. The judge, kill and tidy decisions are shared with linux. This matches reference build `19f30c46` and was validated on a macOS VM. ([#370](https://github.com/schubydoo/claustrum/pull/370))
- claustrum now implements plugins.prune, a new plugins.* namespace method from reference build `19f30c46`. Under the run/<clientId>/ socket layout, it removes cached CLI plugin directories not used within minAgeDays, and it keeps live (session-referenced) and young ones. It leaves the shared legacy plugins untouched for any other install whose daemon on the host still answers or cannot be ruled out as gone. It is advertised as the 19th server.capabilities method. ([#357](https://github.com/schubydoo/claustrum/pull/357))
- claustrum now implements the `-probe-cli <path>` mode from reference build `19f30c46`, a one-shot bounded `<path> --version` runnability probe that always exits 0. When the CLI runs, it prints nothing. When the fixed 30s deadline had to kill the CLI, it prints `__CLI_HUNG__`. When the binary is missing or does not run, it prints `__CLI_BAD__`. ([#358](https://github.com/schubydoo/claustrum/pull/358))
- The startup orphan reap now runs on darwin. It was linux-only before. On darwin it reads a live process with `ps`, because darwin has no `/proc`. For each recorded child, it matches the live process to the record: same UTC start-time, process group leader, program, run-dir marker and direct-child marker. If every point matches, it ends the process group. So it never ends an unrelated process. This matches reference build `19f30c46` and was validated on a macOS VM. ([#369](https://github.com/schubydoo/claustrum/pull/369))
- At startup the daemon now ends the process groups of children a since-exited predecessor daemon of the same run dir left orphaned. It first matches each live process to its record, so it does not end an unrelated process. This matches reference build `19f30c46`. ([#363](https://github.com/schubydoo/claustrum/pull/363))
- `process.reattach` now closes the connection it replaces, matching reference build `90fca6e6`. A reattach already transferred the frame stream, so the previously attached connection stopped receiving frames. It stayed open, though, and gave a client no sign that the session had moved. The daemon now logs `[Server] closing connection <addr>: process <id> reattached from another connection` and closes it once. The idle watcher shares the same deliberate-close flag, so a superseded connection is never closed or logged a second time. ([#389](https://github.com/schubydoo/claustrum/pull/389))
- git.worktree_create now accepts an `existingBranch` param that attaches the new worktree to a local branch that already exists. Its success result gains a `branch` field that names the checked-out branch, and the `git.worktree_create.existingBranch` capability is advertised. This matches reference build `19f30c46`. ([#356](https://github.com/schubydoo/claustrum/pull/356))
- `git.worktree_create` now seeds a new worktree the way the reference does. It copies the git-ignored files under `.claude/`, except `.claude/worktrees/`. It passes `-z`, so a filename holding a tab, a quote, a backslash or a non-ASCII byte is copied instead of silently dropped. It also skips nine Claude runtime-state paths such as `scheduled_tasks.json` and `mailbox`, matching reference build `90fca6e6`. The first two were older gaps, measured on a linux VM against `19f30c46` and `90fca6e6` alike. ([#388](https://github.com/schubydoo/claustrum/pull/388))

### Fixes

- On macOS the host cleaner now bounds every `lsof` run three ways. It sets a 15-second command deadline and a 1-second wait for the output pipe to close. After 17 seconds it gives up on the run. Before, the run had no bound at all, so a stalled `lsof` held a whole cleaner pass open. The third bound is the one that matters for a process wedged in the kernel, which neither of the others can end. These values are claustrum's own and are not probe-measured, because staging them needs an `lsof` that hangs. The cleaner also verifies a candidate daemon's listener first, before it inspects and samples the process. This order keeps a candidate that is about to be refused from costing a three-second sampling window. A run the cleaner gave up on now reads as busy rather than idle. On a host where `lsof` cannot answer, the cleaner therefore no longer stops a daemon that is still serving a client. That last part is divergence D17. Its reference side is not probe-measured. ([#392](https://github.com/schubydoo/claustrum/pull/392))
- The host cleaner's busy debounce now samples for a 3-second window with a two-sample minimum. Before, it took ten fixed samples 100 ms apart, so it settled after about 900 ms. It also runs on linux at all now: the linux version was a constant `false`, so the spare for an idle daemon that still shows a live connection never fired there. On linux the orphan reap also treats a `/proc` process with a `vsize` of 0 as gone. The host cleaner also re-checks a daemon's identity immediately before it sends `SIGTERM`. A pid that a different process took over during the sampling window is now left alone. These values and checks are claustrum's own and are not probe-measured, because both paths sit behind slow age gates. ([#390](https://github.com/schubydoo/claustrum/pull/390))
- The `-probe-cli` and `-install` modes now ignore SIGPIPE, so a closed stdout no longer kills them mid-write. ([#362](https://github.com/schubydoo/claustrum/pull/362))
- On Unix, claustrum now sets the RLIMIT_NOFILE soft limit of the daemon to min(hard, 65536) at serve startup. As a result, process.spawn children inherit that soft limit, matching reference build `19f30c46`. The min(hard) cap is claustrum's own, not probe-measured. ([#374](https://github.com/schubydoo/claustrum/pull/374))
- A reaped process still inside its exit drain now reports `running:false` on `process.reattach`. A `process.stdin` write of fresh bytes answers `-32602 Process not running` there too, so `applied` and `stdinApplied` stop counting bytes that the closed pipe discards. An offset gap still answers `-32003` and a wholly duplicate write still succeeds. Reference build `90fca6e6` reports `running:false` and refuses the fresh write inside the drain, measured on a linux VM. Build `19f30c46` answered `running:true` there and accepted the write. ([#387](https://github.com/schubydoo/claustrum/pull/387))

## 1.11.1 (2026-09-10)

[Compare with 1.11.0](https://github.com/schubydoo/claustrum/compare/v1.11.0...v1.11.1)

### Fixes

- `-install` on linux now runs `ldd --version` first and reports `libc` from its output (`musl` when the banner says musl, `glibc` for any other output), consulting the `/lib/ld-musl-*.so.*` loader glob only when `ldd` produced nothing, so a glibc host that also carries a musl loader marker now reports `glibc` instead of `musl`, matching reference build 3ef9370. ([#345](https://github.com/schubydoo/claustrum/pull/345))

## 1.11.0 (2026-09-09)

[Compare with 1.10.0](https://github.com/schubydoo/claustrum/compare/v1.10.0...v1.11.0)

### Features

- `server.capabilities` now advertises a per-boot `instanceId` and `startedAt` (unix milliseconds) between `methods` and `features`, and appends the `server.instance_id` feature (always last), matching reference build 4534d86's instanceId, startedAt and server.instance_id additions on every OS. ([#314](https://github.com/schubydoo/claustrum/pull/314))
- The process `exit` stream frame now carries `signal` (the terminating signal name, unix only) and `killedBy` after `exitCode`, with both omitempty so a normal exit stays byte-identical. `killedBy` is `client` for process.kill and process.killAndWait, matching reference build 4534d86, and `shutdown` for the shutdown sweep, which is not probe-measured. ([#315](https://github.com/schubydoo/claustrum/pull/315))
- `-install` now instruments the `-cli-url` download to match reference build 4534d86: `__INSTALL_PROGRESS__` ticker lines to stdout, a `fetch` stats object appended to `__INSTALL_RESULT__`, and an always-on 60-second read-idle stall abort (`download stalled: no data for 60s after <got>/<total> bytes`), while the opt-in total-download deadline (D12) stays off by default. ([#318](https://github.com/schubydoo/claustrum/pull/318))
- If a newer daemon takes over its socket path and no client is connected, a `-serve` daemon now shuts itself down. This matches reference build 4534d86. The daemon checks every 60 seconds and makes two self-probes after a 10-minute wait. These two timings are claustrum's own, not probe-measured. Without orphan-exit the daemon stays up indefinitely, because the idle timeout closes only an idle connection and never the daemon. ([#321](https://github.com/schubydoo/claustrum/pull/321))
- On Linux and macOS a `-serve` daemon now holds an exclusive lock on `daemon.lock` in its socket directory. At startup it evicts a prior live daemon of the same socket with SIGTERM then SIGKILL before taking over. This matches reference build 4534d86. On macOS claustrum also verifies the lock holder is our serve process before it signals it, a hardening divergence recorded as D15. Windows keeps the socket rebind handoff and gains no run-dir lock. ([#320](https://github.com/schubydoo/claustrum/pull/320))
- `process.spawn` now supersedes a prior running process of the same stream-json CLI session (`--session-id`/`--resume`, unless `--fork-session`), terminating it via the SIGTERM-then-SIGKILL path, matching reference build 4534d86; a spawn with no session key or a different session id supersedes nothing. ([#319](https://github.com/schubydoo/claustrum/pull/319))
- `git.worktree_create` now accepts a caller-supplied `timeoutMs` (milliseconds) that bounds the worktree add and checkout, answers `errorCode:"timeout"` when it fires, and advertises the `git.worktree_create.timeoutMs` feature, matching reference build 4534d86 (absent or 0 arms no deadline, so the default reply stays byte-identical). ([#317](https://github.com/schubydoo/claustrum/pull/317))

### Fixes

- The daemon now rotates the previous `remote-server.log` to `remote-server.log.old` on start instead of deleting it, matching the reference `4534d86`, and still never follows a symlinked log or writes into a file it does not own. ([#333](https://github.com/schubydoo/claustrum/pull/333))
- git.worktree_create now reproduces the reference's behaviour when the checkout leaves a pipe-holding descendant: it caps the post-checkout drain at a fixed ~5s from git's own exit and SIGKILLs the process group, then answers success (worktree kept) when the caller `timeoutMs` exceeds that drain, else `errorCode:"timeout"` ("deadline expired after the checkout finished") with the worktree rolled back — instead of blocking for the descendant's whole lifetime; the no-deadline default stays unbounded, matching the reference. ([#323](https://github.com/schubydoo/claustrum/pull/323))
- git.status now passes `--attr-source=<empty-tree>` (when the runtime git supports it, added in 2.40) so a repository's in-repo `.gitattributes` cannot influence the status output or run its filter commands during `git status`, and runs with `GIT_OPTIONAL_LOCKS=0` so status does not refresh or rewrite the worktree index, both matching reference build 4534d86 (the status output is unchanged either way). ([#327](https://github.com/schubydoo/claustrum/pull/327))
- git.status now keeps the leading space on the first change line (for example ` M a.txt`), passing the porcelain through verbatim to match reference builds 7d193f89 and 4534d86, instead of the older 5db5e4a behaviour that trimmed the first line's leading space. ([#326](https://github.com/schubydoo/claustrum/pull/326))
- claustrum now pins reference build `4534d86`: `git.status` of a linked worktree runs through an isolated temp gitdir matching the reference (byte-identical on Linux and macOS), the one Windows divergence D16 is documented (the reference's own git.status of a linked worktree errors on Windows while claustrum returns the correct status), and the reference-build ledger and upstream-tracking are updated. ([#334](https://github.com/schubydoo/claustrum/pull/334))
- The daemon's run-dir-lock eviction ladder (SIGTERM/SIGKILL plus the `previous owner of <rundir>: terminated|killed|survivor` summary), held-by-`--stop`, flock-unsupported, and orphan-exit log messages now match the reference `4534d86` wording (measured at runtime); this is off-wire, and claustrum keeps its own level tag and startup banner, and the holder-refusal and changed-hands lines keep claustrum's wording. ([#332](https://github.com/schubydoo/claustrum/pull/332))
- process.stdin now rejects a write with `-32002 stdin backpressure: queue full` once the per-process async stdin queue is full, and the cap is 16 MiB (was 8 MiB), matching the reference `4534d86` — previously a producer that outran a non-reading child blocked the request indefinitely. ([#328](https://github.com/schubydoo/claustrum/pull/328))
- process.stdin now evaluates the offset idempotency verdict before the running check, matching the reference `4534d86`: on an exited process an offset gap returns `-32003` and a wholly-duplicate write returns `success` with `duplicate:true`, instead of `-32602 Process not running`. ([#329](https://github.com/schubydoo/claustrum/pull/329))
- git.worktree_create now matches the reference `4534d86` on a failed `git worktree add`: the error message is reported on a single line (git's stderr lines joined with a space, no longer a literal newline), and the pre-created leaf directory is rolled back so a retry at the same path with a fresh branch succeeds, while a pre-existing branch is left intact. ([#330](https://github.com/schubydoo/claustrum/pull/330))
- git.worktree_remove now deletes the branch with a raw `update-ref --no-deref -d` instead of `git branch -D`, matching the reference `4534d86`: the branch ref and reflog are still removed, but the branch's `[branch "<name>"]` config section is left intact rather than dropped. ([#331](https://github.com/schubydoo/claustrum/pull/331))

## 1.10.0 (2026-09-01)

[Compare with 1.9.0](https://github.com/schubydoo/claustrum/compare/v1.9.0...v1.10.0)

### Features

- Track reference `claude-ssh` build `7d193f89`: `git.worktree_create`/`git.worktree_remove` accept a `worktreeRoot` to place the session worktree outside the repository (the `external_root` capability), guarded by an ownership/writability check, two-level containment, an empty-directory requirement, and a `.claude-managed-worktrees` marker; a `baseRepo` that itself sits under a managed-worktrees tree is refused. ([#288](https://github.com/schubydoo/claustrum/pull/288))
- `files.list` reports `open <p>: not a directory` for a non-directory. ([#287](https://github.com/schubydoo/claustrum/pull/287))
- Track reference `claude-ssh` build `7d193f89`: a repository whose git config cannot be enumerated is refused rather than run unhardened, `git.worktree_create` failure output is capped at 512 bytes, and git operations honour the user's global excludes file. ([#288](https://github.com/schubydoo/claustrum/pull/288))
- `git.status` now requires `baseRepo`, reports status only for a session worktree of it, and lists untracked files in subdirectories individually (`--untracked-files=all`). ([#287](https://github.com/schubydoo/claustrum/pull/287))
- Git reads and worktree creation run under the reference's git-invocation hardening profiles, and `server.capabilities` advertises the new `git.status.baseRepo` and `git.worktree.external_root` features. ([#287](https://github.com/schubydoo/claustrum/pull/287))
- Track reference `claude-ssh` build `7d193f89`: the daemon closes idle client connections after five minutes of inactivity. ([#289](https://github.com/schubydoo/claustrum/pull/289))
- Track reference `claude-ssh` build `7d193f89` (Claude Desktop for Linux 1.37937.1): `server.version` is removed and now answers `-32601`. ([#287](https://github.com/schubydoo/claustrum/pull/287))
- Track reference `claude-ssh` build `7d193f89`: a daemon restart hands the listening socket off cleanly, so reconnecting sessions are not left with a broken socket. ([#289](https://github.com/schubydoo/claustrum/pull/289))
- Track reference `claude-ssh` build `7d193f89`: a new worktree is seeded only with untracked files named by both `.worktreeinclude` and git's ignore rules, and `.claude/` is no longer copied unconditionally. ([#288](https://github.com/schubydoo/claustrum/pull/288))
- `git.worktree_create`/`git.worktree_remove` by default confine worktrees to inside the repository, and `git.worktree_remove` refuses a locked worktree and prunes the registration on removal. ([#287](https://github.com/schubydoo/claustrum/pull/287))

### Fixes

- On Windows, gate the external worktree-location capability off to match the reference: `git.worktree_create`/`worktree_remove` refuse any `worktreeRoot` with "a custom worktree location is not supported on Windows hosts yet", and `server.capabilities` drops `git.worktree.external_root` from its features on Windows. ([#297](https://github.com/schubydoo/claustrum/pull/297))
- On Windows, skip the dial-based daemon predecessor probe: `livePredecessorIdent` returns nil (OS-split into `livepred_unix.go` / `livepred_windows.go`), since the probe has no observable effect there — a live-predecessor second launch is the same ~0.01s either way, matching the reference — with detection kept on unix only. ([#295](https://github.com/schubydoo/claustrum/pull/295))
- `server.shutdown` now replies `{"ok":true}` before the daemon stops. The reference does not send that frame reliably. `-stop` still prints nothing. ([#298](https://github.com/schubydoo/claustrum/pull/298))
- Fix `isSocketDead` so a daemon-handoff dial that fails with a wrapped `ENOENT` (the socket unlinked between the launcher's stat and its dial) is classified as a dead predecessor, closing a race that could stall the launcher until the daemon-start deadline. ([#293](https://github.com/schubydoo/claustrum/pull/293))
- On Windows, recognise a refused AF_UNIX handoff dial (`WSAECONNREFUSED`, 10061) as a dead socket via an OS-split `isConnRefused`, so the launcher's stale-socket detection fires there as it already does on POSIX (`ECONNREFUSED`). ([#294](https://github.com/schubydoo/claustrum/pull/294))
- On Windows, refuse a `git.worktree_create`/`worktree_remove` path whose component ends in a dot or space or contains a colon — Windows reads it as a different name — with the reference's spelling refusal, instead of letting it fall through to a later, inconsistent failure. ([#296](https://github.com/schubydoo/claustrum/pull/296))

## 1.9.0 (2026-08-15)

[Compare with 1.8.0](https://github.com/schubydoo/claustrum/compare/v1.8.0...v1.9.0)

### Features

- The daemon can now append every JSON-RPC frame in both directions to a JSONL capture file for diagnostics, opt-in via `-wire-log` (with `-wire-log-max-string` bounding how much of each string value is kept, 0 for whole payloads) or the matching `wire-log` / `wire-log-max-string` keys in `claustrum.conf`, off by default, with credentials redacted by key only (best-effort — a secret inside a payload string is not caught); it is a pure side channel, so frames on the wire are byte-identical whether or not it is on. ([#268](https://github.com/schubydoo/claustrum/pull/268))

## 1.8.0 (2026-08-09)

[Compare with 1.7.3](https://github.com/schubydoo/claustrum/compare/v1.7.3...v1.8.0)

### Features

- `-install` no longer bounds the `-cli-url` download at 5 minutes by default, so a slow-but-honest download the reference completes now succeeds rather than failing with `cliError "download failed: context deadline exceeded (Client.Timeout or context cancellation while reading body)"`; opt-in via `-cli-download-timeout` or the `cli-download-timeout` key in `claustrum.conf`. ([#246](https://github.com/schubydoo/claustrum/pull/246))
- `-install` no longer bounds the `<cli> --version` runnability probe at 15 seconds by default, so a slow-but-working CLI installs instead of failing with `cliError "installed cli at <path> is not runnable"` and having its staged binary deleted; opt-in via `-cli-probe-timeout` or the `cli-probe-timeout` key in `claustrum.conf`. ([#245](https://github.com/schubydoo/claustrum/pull/245))
- `-install` no longer caps the decompressed CLI or the download body at 512 MiB by default, so a large CLI installs instead of failing with a `cliError` the reference daemon never produces; opt-in via `-max-cli-bytes` or the `max-cli-bytes` key in `claustrum.conf`. ([#238](https://github.com/schubydoo/claustrum/pull/238))
- `files.extract_tar` no longer caps extraction at 512 MiB by default, so a large tree extracts instead of failing with an error the reference daemon never produces; the cap is now opt-in via `-max-extract-bytes` or the `max-extract-bytes` key in `claustrum.conf`. ([#236](https://github.com/schubydoo/claustrum/pull/236))
- `files.read` no longer refuses a non-regular path by default, so reading a character device such as `/dev/null` returns `{"content":"","exists":true}` as the reference daemon does instead of a claustrum-only `-32602 "files.read: not a regular file"`; the guard is now opt-in via `-files-read-regular-only` or the `files-read-regular-only` key in `claustrum.conf`, which restores the bound on a writerless FIFO and on unbounded device reads. ([#250](https://github.com/schubydoo/claustrum/pull/250))
- The daemon no longer bounds every `git` invocation at 60 seconds by default, so a slow-but-honest git on a large or cold repository completes instead of being SIGKILLed into a claustrum-only `-32603 "signal: killed"` (or a `git worktree remove timed out after …`) where the reference showed no such deadline at the durations probed; now opt-in via `-git-timeout` or the `git-timeout` key in `claustrum.conf`. ([#248](https://github.com/schubydoo/claustrum/pull/248))
- `-install` no longer bounds the linux `ldd --version` libc probe at 5 seconds by default, so a slow `ldd`'s answer stands instead of being killed into a fallback classification — the reference daemon showed no such deadline against a stalled `ldd` at the durations probed; the deadline is now opt-in via `-libc-probe-timeout` or the `libc-probe-timeout` key in `claustrum.conf`. ([#251](https://github.com/schubydoo/claustrum/pull/251))

### Fixes

- The `exit` stream frame now arrives at most 5 seconds after a spawned process exits, instead of waiting forever when the command left a background grandchild holding its stdout. ([#186](https://github.com/schubydoo/claustrum/pull/186))
- A reply's `id` is now the request's id decoded and re-encoded rather than the raw bytes echoed back, so a non-integer id such as `1.0`, `1e2` or `{"b":1,"a":2}` is canonicalized exactly as the reference returns it. ([#188](https://github.com/schubydoo/claustrum/pull/188))
- `-install` now creates the CLI directory chain owner-only (`0700`) like the reference, instead of `0755` which left the installed CLI world-traversable. ([#191](https://github.com/schubydoo/claustrum/pull/191))
- A non-200 CLI download now reports `download failed with status <code>` like the reference, instead of a differently-worded message that also leaked the download URL into the `__INSTALL_RESULT__` line. ([#197](https://github.com/schubydoo/claustrum/pull/197))
- A zero-byte `-token-file` is now a fatal startup error instead of producing a daemon that listens but can never be authenticated to, and the daemon now logs a failed token-file unlink, a child stream read error, and a discarded stdin queue rather than passing over them in silence. ([#200](https://github.com/schubydoo/claustrum/pull/200))
- Report the reference daemon's error text for `files.list` on a non-directory, `files.extract_tar` failing to open the archive, and `process.spawn` with an unusable `cwd`. ([#175](https://github.com/schubydoo/claustrum/pull/175))
- Expand a leading `~` to the home directory on every path parameter, so `files.*`, `git.*` and `process.spawn` no longer fail or create a literal `~` directory. ([#176](https://github.com/schubydoo/claustrum/pull/176))
- A `~`-prefixed path is now cleaned lexically like the reference — `~/link/../x` means `~/x` even when `link` is a symlink, `~//f` and `~/a/./b` and a trailing `~/wt/` collapse, and bare `~` alone stays verbatim — which is wire-visible on eight frames, most sharply on `files.stat`/`files.validate` where a trailing separator on a regular file previously answered `not a directory` and now succeeds. ([#205](https://github.com/schubydoo/claustrum/pull/205))
- `files.extract_tar` now carries the reference's `create <entry>: ` prefix when an archive entry's target lands on an existing directory, so the error field reads `create ../sub: open <dest>: is a directory` instead of the bare Go error. ([#226](https://github.com/schubydoo/claustrum/pull/226))
- `files.extract_tar` now refuses a Windows volume or UNC share root as `destDir` — previously only the literal `/` was refused, so `C:\` passed the guard and reached the `os.RemoveAll` that clears the destination before extracting. ([#225](https://github.com/schubydoo/claustrum/pull/225))
- `files.read` now applies the reference's 256 KiB (262144-byte) default cap when `maxBytes` is absent, zero, or negative, instead of reading the file without any limit; an explicit positive `maxBytes` is still honored verbatim. ([#189](https://github.com/schubydoo/claustrum/pull/189))
- Wait for the login-shell PATH extraction before the first `process.spawn` builds its child environment, so the first command finds binaries in `~/.local/bin` and nvm. ([#168](https://github.com/schubydoo/claustrum/pull/168))
- `git.list_branches` reads git's stdout only and reports a failed `for-each-ref` as `-32603 exit status <n>`, so a broken ref no longer lists git's `warning:` line as a branch and a corrupt refs database no longer returns that failure as branch names. ([#213](https://github.com/schubydoo/claustrum/pull/213))
- `git.status` and `git.list_branches` now recognize a bare repository and a `.git` directory as repositories, and `git.worktree_create` ignores a `sourceBranch` that is not a local branch instead of failing the request. ([#178](https://github.com/schubydoo/claustrum/pull/178))
- `git.status` now trims the whole porcelain output before splitting it, so the first change loses its leading space and every later one keeps it, matching the reference. ([#185](https://github.com/schubydoo/claustrum/pull/185))
- Keep the leading space on `git.status` porcelain lines so a client can tell a staged change from an unstaged change. ([#167](https://github.com/schubydoo/claustrum/pull/167))
- `git.status` now reads only git's stdout, so warnings git writes to stderr (an unreadable `core.excludesFile`, for example) no longer appear as entries in `changes` and no longer make a clean repo report as dirty. ([#193](https://github.com/schubydoo/claustrum/pull/193))
- The daemon now recovers from a panic in any request handler instead of crashing, replying `-32603 "recovered panic: <v>"` and staying up for other connections, so a handler bug can no longer orphan managed child processes or leave a stale socket behind. ([#243](https://github.com/schubydoo/claustrum/pull/243))
- `-install` no longer executes `ldd` when the musl loader marker already answers the question, and it consumes the local `-cli-zst` blob once decompression succeeds rather than only on a fully successful install — both matching the reference. ([#216](https://github.com/schubydoo/claustrum/pull/216))
- `-install` now removes leftover `.fetch-*` download temporaries, which previously counted against `-cli-keep` and could delete every real CLI version, and it prunes only after an install that succeeded. ([#180](https://github.com/schubydoo/claustrum/pull/180))
- `-install` stages the CLI at `.fetch-<random>` and sweeps stray `*.zst` blobs so leftovers no longer take a `-cli-keep` slot; an occupied `cliPath` is cleared instead of failing with a rename error; a failed cli-dir creation carries the `mkdir cli dir: ` prefix; `-cli-version` must name a single entry inside `-cli-dir`, so a version reaching outside via `..` or a symlink can no longer delete a directory there, and one the orphan sweep claims (`.fetch-*` or `*.zst`) is refused; the new CLI is renamed into place before the old one is cleared, so two installs in one cli-dir cannot leave it empty; if another install reclaims its staging file, it retries once instead of failing. ([#196](https://github.com/schubydoo/claustrum/pull/196))
- `process.killAndWait` clamps `timeoutMs` at 30000 ms instead of 600000 ms, so a caller asking for a longer grace against a signal-ignoring child now gets its exit frame at 30 s, matching the reference. ([#214](https://github.com/schubydoo/claustrum/pull/214))
- The login-shell PATH is now applied only to spawned children, not the daemon's own environment, so the daemon no longer resolves its own `git` through the user's PATH; a non-executable `$SHELL` falls back to a usable shell instead of failing extraction, and a missing PATH sentinel is logged with the shell's output. ([#199](https://github.com/schubydoo/claustrum/pull/199))
- Login-shell PATH extraction now gives up after 4 seconds instead of 10, matching the reference, so a slow login shell no longer delays the first `process.spawn` or hands spawned children a PATH the reference would not have applied. ([#190](https://github.com/schubydoo/claustrum/pull/190))
- `-install` now reports `musl` when a musl loader of any architecture is present, and reports no libc at all on macOS and Windows, matching the reference daemon on Windows. ([#183](https://github.com/schubydoo/claustrum/pull/183))
- `process.kill` and `process.killAndWait` now match signal names case-sensitively and no longer map `QUIT` to `SIGQUIT`, so a request naming `quit` sends `SIGTERM` like the reference instead of a `SIGQUIT` that dumps core. ([#203](https://github.com/schubydoo/claustrum/pull/203))
- Reject a negative `offset` on `process.stdin` and a negative `fromSeq` on `process.reattach`, which before silently dropped the first bytes of the child's stdin. ([#173](https://github.com/schubydoo/claustrum/pull/173))
- `files.stat`, `files.read` and `files.validate` now report a stat failure other than "does not exist" instead of the missing-path result — e.g. a path component that is a file. ([#177](https://github.com/schubydoo/claustrum/pull/177))
- Exited processes are now dropped from the process table 15 minutes after they finish, freeing their replay buffers, so `process.reattach` on a long-finished id reports `found:false` as the reference does. ([#187](https://github.com/schubydoo/claustrum/pull/187))
- `process.killAndWait` now waits 7 seconds for a SIGKILL'd process to be reaped instead of 5, matching the reference daemon, so a child that is reaped between those two points is reported as dead rather than still running. ([#242](https://github.com/schubydoo/claustrum/pull/242))
- `process.reattach` now transfers the frame stream to the reattaching connection like the reference, so a previously attached connection stops receiving instead of both getting every frame after a resume. ([#202](https://github.com/schubydoo/claustrum/pull/202))
- `files.extract_tar` now refuses a `destDir` that is or contains the home directory, so a tilde or relative path can no longer reach the recursive delete it performs before unpacking — paths under home, such as `~/.claude/…`, are unaffected. ([#231](https://github.com/schubydoo/claustrum/pull/231))
- `git.worktree_remove` now refuses a `worktreePath` that is or contains the home directory, so a tilde or relative path can no longer reach the recursive delete it performs when git fails — the method previously had no path guard of any kind. ([#232](https://github.com/schubydoo/claustrum/pull/232))
- `-serve` now writes its output to `remote-server.log` beside the socket (mode 0600) instead of the launcher's stdout and stderr, and the file survives a graceful shutdown. ([#181](https://github.com/schubydoo/claustrum/pull/181))
- The per-process replay buffer counts its 16 MiB cap in serialized frame bytes, not base64 payload alone, so `process.reattach`'s `firstSeq` matches the reference on small-frame workloads instead of retaining ~9% too many frames. ([#215](https://github.com/schubydoo/claustrum/pull/215))
- Cap the per-process replay buffer at 16 MiB instead of 50 MiB, so `process.reattach` reports the same `firstSeq` floor as the reference daemon. ([#174](https://github.com/schubydoo/claustrum/pull/174))
- `git.info` emits `repoSlug` only for a canonical `github.com` remote whose owner and repo pass the reference's charset rules, not for any remote URL with two path segments, so GitLab, Bitbucket, self-hosted, and `www.github.com` remotes report `""`. ([#192](https://github.com/schubydoo/claustrum/pull/192))
- `claustrum -serve` with neither `-token-file` nor `-token-fd` now daemonizes and refuses to start in the detached child, so the launcher reports its ~10s accept timeout as the reference does, instead of exiting immediately with the specific reason. ([#217](https://github.com/schubydoo/claustrum/pull/217))
- `-serve` now creates a missing socket directory (mode `0700`) instead of refusing to start, and waits until the daemon is accepting before returning, so a client connecting immediately after launch no longer races an unopened socket. ([#195](https://github.com/schubydoo/claustrum/pull/195))
- claustrum now prefers zsh over bash when `$SHELL` is unusable and discards a login PATH whose extraction timed out, both matching the reference. ([#212](https://github.com/schubydoo/claustrum/pull/212))
- `server.shutdown` is no longer authenticated, matching the reference, so `claustrum --stop --socket <sock>` works with no `CLAUDE_RPC_TOKEN`; every other method still requires auth. ([#206](https://github.com/schubydoo/claustrum/pull/206))
- `process.kill` and `process.killAndWait` now deliver a non-KILL signal to the spawned process alone, not its whole process group, so a graceful stop no longer kills the background jobs the command started, while `escalate:true` still sweeps the group with SIGKILL as the reference does. ([#194](https://github.com/schubydoo/claustrum/pull/194))
- Pipelined `process.stdin` requests on one connection now reach the child in the order they were sent, instead of racing and scrambling the byte stream. ([#201](https://github.com/schubydoo/claustrum/pull/201))
- `-stop` now gives up waiting for the daemon's reply after 2 seconds like the reference instead of blocking forever, and no longer echoes that reply frame to stdout. ([#198](https://github.com/schubydoo/claustrum/pull/198))
- `claustrum -stop` now unlinks the socket path on every exit path — including when the dial fails and no daemon was ever reached — matching the reference, so a stale socket no longer blocks the next `-serve` from binding. ([#217](https://github.com/schubydoo/claustrum/pull/217))
- `git.worktree_create` now copies `.claude/` and the files named by `.worktreeinclude` into the new worktree, which previously came up with tracked files only. ([#182](https://github.com/schubydoo/claustrum/pull/182))
- `git.worktree_remove` now deletes the branch given in `branchName`, including a branch that is not merged, in place of leaving it in the repository. ([#179](https://github.com/schubydoo/claustrum/pull/179))
- `git.worktree_remove` now removes the worktree directory itself when git refuses (e.g. a locked worktree) and reports `success:false` with an `error` when that cleanup also fails, instead of answering `success:true` while leaving the directory in place; a `git worktree remove` that hits claustrum's opt-in git deadline is reported rather than treated as a refusal, so a wedged git no longer triggers that cleanup. ([#204](https://github.com/schubydoo/claustrum/pull/204))

### Performance

- `-install` streams the download to a temporary file and hashes it as it arrives, and hashes and decompresses the local `-cli-zst` blob straight from disk, so peak memory is flat in the blob size (measured 886 MB to 10 MB on a 400 MiB download) with no change to any `cliError` or install outcome. ([#238](https://github.com/schubydoo/claustrum/pull/238))

## 1.7.3 (2026-07-25)

[Compare with 1.7.2](https://github.com/schubydoo/claustrum/compare/v1.7.2...v1.7.3)

### Fixes

- `-version` now reports a build time on `go install pkg@version` builds — such builds embed no `vcs.time`, receive no `-ldflags`, and `debug.BuildInfo` has no timestamp field, so `-version` printed `built unknown`; the release pipeline now bakes the version and a UTC timestamp into the source it tags (`buildstamp.go`, written by `knope prepare-release`) and reports it when the resolved module version matches that release exactly, while a pseudo-version install (`@main`, `@<sha>`) still prints `unknown` and `-ldflags`/`vcs.time` continue to take precedence. ([#163](https://github.com/schubydoo/claustrum/pull/163))

## 1.7.2 (2026-07-25)

[Compare with 1.7.1](https://github.com/schubydoo/claustrum/compare/v1.7.1...v1.7.2)

### Fixes

- `-version` now reports the module version for `go install pkg@version` builds — such builds carry no `vcs.*` build settings (they compile from the module cache, which has no VCS context), so the fallback found nothing and reported the `claustrum-dev` sentinel even for a binary installed at a real tag; it now falls back to `debug.BuildInfo.Main.Version`, keeping the precedence `-ldflags` > `vcs.revision` > module version > sentinel, so downstream version checks that parse `-version` can confirm a `go install` build's version. ([#161](https://github.com/schubydoo/claustrum/pull/161))

## 1.7.1 (2026-07-12)

[Compare with 1.7.0](https://github.com/schubydoo/claustrum/compare/v1.7.0...v1.7.1)

### Bug Fixes

* **test:** give readTokenFD sole fd ownership to stop coverage flake ([#136](https://github.com/schubydoo/claustrum/issues/136)) ([c8e4775](https://github.com/schubydoo/claustrum/commit/c8e4775eb3af194126523b867dbc3896b1dfeff9))

## 1.7.0 (2026-07-11)

[Compare with 1.6.0](https://github.com/schubydoo/claustrum/compare/v1.6.0...v1.7.0)

### Features

* add opt-in Windows named-pipe transport (-listen-pipe) ([#134](https://github.com/schubydoo/claustrum/issues/134)) ([606fb2b](https://github.com/schubydoo/claustrum/commit/606fb2b5265ca85c345b3b2970430ce9201c6221))

## 1.6.0 (2026-07-11)

[Compare with 1.5.0](https://github.com/schubydoo/claustrum/compare/v1.5.0...v1.6.0)

### Features

* persist auth token to daemon.token for client reconnect (ref 5db5e4a) ([#131](https://github.com/schubydoo/claustrum/issues/131)) ([3007358](https://github.com/schubydoo/claustrum/commit/3007358308ec015c5eec2ce950ca75814993af9b))

## 1.5.0 (2026-07-03)

[Compare with 1.4.0](https://github.com/schubydoo/claustrum/compare/v1.4.0...v1.5.0)

### Features

* opt-in claustrum.conf config file for divergences (CT-3) ([#128](https://github.com/schubydoo/claustrum/issues/128)) ([f9b4743](https://github.com/schubydoo/claustrum/commit/f9b474327e5dfdcb89d80ed495e3e0c0a00c251b))

## 1.4.0 (2026-07-03)

[Compare with 1.3.1](https://github.com/schubydoo/claustrum/compare/v1.3.1...v1.4.0)

### Features

* track reference 7c2f88d — killAndWait, stdin offset, git.info repoSlug/defaultBranch ([#120](https://github.com/schubydoo/claustrum/issues/120)) ([3cd5521](https://github.com/schubydoo/claustrum/commit/3cd5521612b6fa94e50a1d85c06bd42a14c4b6f6))

## 1.3.1 (2026-06-12)

[Compare with 1.3.0](https://github.com/schubydoo/claustrum/compare/v1.3.0...v1.3.1)

### Bug Fixes

* namespace the daemonize re-exec sentinel to dodge CLAUDE_SSH_DAEMON_CHILD collision ([#111](https://github.com/schubydoo/claustrum/issues/111)) ([0e60c9c](https://github.com/schubydoo/claustrum/commit/0e60c9cd5856be1f44d4c38b86daf9526cfc651f))

## 1.3.0 (2026-06-12)

[Compare with 1.2.0](https://github.com/schubydoo/claustrum/compare/v1.2.0...v1.3.0)

### Features

* opt-in -keep-children serve flag to survive daemon restart (CT-2) ([#108](https://github.com/schubydoo/claustrum/issues/108)) ([5da6f3f](https://github.com/schubydoo/claustrum/commit/5da6f3faf8326fbec21634bd6085efbd613ad50b))
* opt-in wantPid (pid + startTime) on process.spawn/reattach (CT-1) ([#105](https://github.com/schubydoo/claustrum/issues/105)) ([ae8e0d6](https://github.com/schubydoo/claustrum/commit/ae8e0d680f11995bb331e122c4777fe6a68cd1ba))

## 1.2.0 (2026-06-12)

[Compare with 1.1.0](https://github.com/schubydoo/claustrum/compare/v1.1.0...v1.2.0)

### Features

* enforce "result types are ordered structs, not maps" via ast-grep ([#104](https://github.com/schubydoo/claustrum/issues/104)) ([f5512d7](https://github.com/schubydoo/claustrum/commit/f5512d7eda424c4d02a5ba345e6516418cbd1ba7))


### Bug Fixes

* filter hidden entries from files.list to match the reference ([#98](https://github.com/schubydoo/claustrum/issues/98)) ([23d2732](https://github.com/schubydoo/claustrum/commit/23d27325c413fbe5e3ae0437ad45af7cc42de250))

## 1.1.0 (2026-06-10)

[Compare with 1.0.1](https://github.com/schubydoo/claustrum/compare/v1.0.1...v1.1.0)

### Features

* -token-fd to pass the auth token via a descriptor (IMPROVEMENTS [#18](https://github.com/schubydoo/claustrum/issues/18)) ([#80](https://github.com/schubydoo/claustrum/issues/80)) ([37c81ce](https://github.com/schubydoo/claustrum/commit/37c81ce0ab2190ccfde41eb9ecdbf5420873c2b3))
* async process.stdin with bounded backpressure (IMPROVEMENTS [#9](https://github.com/schubydoo/claustrum/issues/9)) ([#69](https://github.com/schubydoo/claustrum/issues/69)) ([d5434d0](https://github.com/schubydoo/claustrum/commit/d5434d04313c4bb9fb140128ab5665d17ce8afc5))
* kill orphaned process on duplicate-id spawn (IMPROVEMENTS [#17](https://github.com/schubydoo/claustrum/issues/17)) ([#79](https://github.com/schubydoo/claustrum/issues/79)) ([b4493b0](https://github.com/schubydoo/claustrum/commit/b4493b06d96a35973bdcacc79972f07a8a5a8d6b))
* opt-in Prometheus metrics endpoint (IMPROVEMENTS [#16](https://github.com/schubydoo/claustrum/issues/16)) ([#78](https://github.com/schubydoo/claustrum/issues/78)) ([3101063](https://github.com/schubydoo/claustrum/commit/31010634e3f54b37ba5aa3cdbe03aac3bf53e37b))
* tiny leveled logger preserving log prefixes (IMPROVEMENTS [#13](https://github.com/schubydoo/claustrum/issues/13)) ([#72](https://github.com/schubydoo/claustrum/issues/72)) ([3955980](https://github.com/schubydoo/claustrum/commit/395598025efc253dc3c7ef5e30ea958392405f64))
* verify -cli-checksum on the -cli-zst path when supplied (D1) ([#65](https://github.com/schubydoo/claustrum/issues/65)) ([72de5a7](https://github.com/schubydoo/claustrum/commit/72de5a7fdbb67a3e18c9347320931f6571742e39))
* Windows process-tree kill via Job Objects (IMPROVEMENTS [#14](https://github.com/schubydoo/claustrum/issues/14)) ([#73](https://github.com/schubydoo/claustrum/issues/73)) ([7a2ef9b](https://github.com/schubydoo/claustrum/commit/7a2ef9bf3a0aa16c499fd289c77c2f1b56d0a5d2))


### Bug Fixes

* add git.info root field to match reference daemon 7cbfa471 ([#60](https://github.com/schubydoo/claustrum/issues/60)) ([dcca081](https://github.com/schubydoo/claustrum/commit/dcca081c688ffc8f20a706e9ec016513930a82ee))
* add HTTP client timeout and response size cap to httpGet ([#59](https://github.com/schubydoo/claustrum/issues/59)) ([e0af84e](https://github.com/schubydoo/claustrum/commit/e0af84edef5e03ca84ef4c48d99403ec03c592b8))
* bound -install ldd libc probe with a timeout ([#63](https://github.com/schubydoo/claustrum/issues/63)) ([8083a4a](https://github.com/schubydoo/claustrum/commit/8083a4a8d6fd69265bef462b7a29cd8625faa335))
* bound git invocations with a timeout (IMPROVEMENTS [#5](https://github.com/schubydoo/claustrum/issues/5)) ([#66](https://github.com/schubydoo/claustrum/issues/66)) ([e7a0746](https://github.com/schubydoo/claustrum/commit/e7a0746ca7911546be493e931193ebd517c18d98))
* bump x/sys to v0.44.0 + Go 1.25 to clear GO-2026-5024 ([#12](https://github.com/schubydoo/claustrum/issues/12)) ([#86](https://github.com/schubydoo/claustrum/issues/86)) ([4e44305](https://github.com/schubydoo/claustrum/commit/4e44305a52709fb6b0e50aa18979f70defca238a))
* cap per-process replay buffer to prevent unbounded memory growth ([#58](https://github.com/schubydoo/claustrum/issues/58)) ([3ce3035](https://github.com/schubydoo/claustrum/commit/3ce3035236714339555ef529a1296b3ef05f6c93))
* cap zstdDecompress output size to prevent disk exhaustion ([#57](https://github.com/schubydoo/claustrum/issues/57)) ([a22b609](https://github.com/schubydoo/claustrum/commit/a22b609c51a6f9a4c1fa5181f0002f85f96adc20))
* guard files.read against non-regular files; cap extractTarGz size ([#56](https://github.com/schubydoo/claustrum/issues/56)) ([1fcb4e8](https://github.com/schubydoo/claustrum/commit/1fcb4e89c65ba50c6dcda579791f921aa14263b3))
* make -install extract atomic via temp + rename (IMPROVEMENTS [#4](https://github.com/schubydoo/claustrum/issues/4)) ([#68](https://github.com/schubydoo/claustrum/issues/68)) ([6c51cde](https://github.com/schubydoo/claustrum/commit/6c51cde30b041d82fe53afba360ff7fb6e29c13c))
* render Material icon shortcodes on the docs site ([#75](https://github.com/schubydoo/claustrum/issues/75)) ([fd1685a](https://github.com/schubydoo/claustrum/commit/fd1685aa74676d8d3bdad35ec0a84ae78687032c))
* run extractLoginPATH in goroutine; add process-group kill on timeout ([#53](https://github.com/schubydoo/claustrum/issues/53)) ([899c1a6](https://github.com/schubydoo/claustrum/commit/899c1a6ceb39a0d1bb68c1cea696fdf663ca96f2))
* skip group-kill on exited children; kill 5 lived mutants; refresh docs ([#90](https://github.com/schubydoo/claustrum/issues/90)) ([f23de46](https://github.com/schubydoo/claustrum/commit/f23de462109b5a24ab549120d8c72b3df962f3d0))
* strip CLAUDE_RPC_TOKEN from spawned child env to match reference binary ([#55](https://github.com/schubydoo/claustrum/issues/55)) ([d5f0149](https://github.com/schubydoo/claustrum/commit/d5f0149a5403d06547f161ff33f680899b70f022))
* use constant-time comparison for the RPC auth token ([#64](https://github.com/schubydoo/claustrum/issues/64)) ([a7bce19](https://github.com/schubydoo/claustrum/commit/a7bce1923de1004aada53cab66507705b56596b5))


### Performance

* marshal stream frames once per emit, not once per subscriber ([#83](https://github.com/schubydoo/claustrum/issues/83)) ([de2ed22](https://github.com/schubydoo/claustrum/commit/de2ed2285b0c33f46aa09bf29bfbfd74e43059d1))


### Build System & Dependencies

* add pre-commit git hook mirroring CI lint (IMPROVEMENTS [#6](https://github.com/schubydoo/claustrum/issues/6)) ([#71](https://github.com/schubydoo/claustrum/issues/71)) ([f6223cc](https://github.com/schubydoo/claustrum/commit/f6223cc815cac3484a8a4f615a57d983059480e0))
* pin the Go toolchain (IMPROVEMENTS [#12](https://github.com/schubydoo/claustrum/issues/12)) ([#67](https://github.com/schubydoo/claustrum/issues/67)) ([fbf4d75](https://github.com/schubydoo/claustrum/commit/fbf4d75f028a122f720c06d6fa6f772af9e943e6))

## 1.0.1 (2026-06-08)

[Compare with 1.0.0](https://github.com/schubydoo/claustrum/compare/v1.0.0...v1.0.1)

### Bug Fixes

* **ci:** reference SLSA generator by semver tag, not SHA ([#44](https://github.com/schubydoo/claustrum/issues/44)) ([e31b52f](https://github.com/schubydoo/claustrum/commit/e31b52fc7ff75df76f1256090fd1056a911b344f))

## 1.0.0 (2026-06-08)


### Features

* clean-room claustrum daemon (18-method JSON-RPC over AF_UNIX) ([8cd3ceb](https://github.com/schubydoo/claustrum/commit/8cd3ceb8388846fe8f1cc3f30e1af834ce863b12))
* match the reference daemon's operational stderr logging ([#17](https://github.com/schubydoo/claustrum/issues/17)) ([693ca38](https://github.com/schubydoo/claustrum/commit/693ca385a6bbfafcba22de5f0ef91ea780db9c94))


### Bug Fixes

* -serve requires -token-file + defaults the socket ([#34](https://github.com/schubydoo/claustrum/issues/34)) ([a897794](https://github.com/schubydoo/claustrum/commit/a8977949c45f010c15b1423d90226e11ff4b70b9))
* default socket + best-effort -stop + -bridge dial framing ([#28](https://github.com/schubydoo/claustrum/issues/28)) ([0166c5e](https://github.com/schubydoo/claustrum/commit/0166c5e35d877f1ac652e2bd1eeffd5ea962dcd7))
* git.info branch resolution for unborn/detached HEAD ([#33](https://github.com/schubydoo/claustrum/issues/33)) ([2892446](https://github.com/schubydoo/claustrum/commit/28924466c7e4604da2c4ce50a9729b08ce837ad9))
* match reference -install checksum + error framing ([#29](https://github.com/schubydoo/claustrum/issues/29)) ([c3b9d17](https://github.com/schubydoo/claustrum/commit/c3b9d176db5a8c1ce74776c0eebaa52c8dbac118))
* match reference extract_tar side effects (destDir wipe, modes, .synced, archive consume) ([#15](https://github.com/schubydoo/claustrum/issues/15)) ([896fd5c](https://github.com/schubydoo/claustrum/commit/896fd5c93dc7cbf41113f44fd87a6083c29f39e8))
* match reference files.list symlink resolution and extract_tar entry-type rejection ([#16](https://github.com/schubydoo/claustrum/issues/16)) ([5a863d2](https://github.com/schubydoo/claustrum/commit/5a863d23c526fac196efa854d7b7a20aaff844e0))
* match reference process.stdin check order and exited-process error ([#36](https://github.com/schubydoo/claustrum/issues/36)) ([4357b34](https://github.com/schubydoo/claustrum/commit/4357b34c354684c7e052c84121cd4bbb34da088f))
* match reference request-size cap (1 MiB) and git non-repo result shapes ([#18](https://github.com/schubydoo/claustrum/issues/18)) ([ef3983f](https://github.com/schubydoo/claustrum/commit/ef3983fdbf08f9cd6340ada4f5020534d4815281))
* reject mistyped params and check auth before version ([#22](https://github.com/schubydoo/claustrum/issues/22)) ([f5dbd85](https://github.com/schubydoo/claustrum/commit/f5dbd85e30782d259ce7b2028e31a968a83abcf2))
* reject zip-slip paths in files.extract_tar (CodeQL go/zipslip) ([#14](https://github.com/schubydoo/claustrum/issues/14)) ([19adf3b](https://github.com/schubydoo/claustrum/commit/19adf3b0f3d5698eb8dc2ca015b872c5ab432ffb))
* strip trailing newline from -serve token file to match reference ([#37](https://github.com/schubydoo/claustrum/issues/37)) ([d906812](https://github.com/schubydoo/claustrum/commit/d906812f42859aaf51d0721722e948bbd6eabad6))
