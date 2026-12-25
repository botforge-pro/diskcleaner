# Changelog

All notable changes to this project are documented in this file. The format is
based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/); while the version
is 0.x, commands and output may still change.

## [0.29.1] - 2026-12-25

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.29.1`.

### Fixed

- `projects` no longer gives up on the Git LFS store of a repository with a
  long history, which failed every run. `git lfs prune --verify-remote` walked
  every commit before checking anything; with `--verify-unreachable` it skips
  that walk, and a repository of a hundred thousand commits takes about three
  minutes. Each object is now checked on the remote before it goes, and with
  `--when-unverified=continue` one the remote does not confirm (no connection,
  or only on this machine) is kept, with a `SKIPPED` line saying so, while the
  rest are pruned. Checked with git-lfs 3.8.1; one too old to know these flags
  fails the step, saying so.

### Added

- Step language: an `estimate` may name `skips` and `says`, printing a
  `SKIPPED` line for each output line that tells what the tool kept.

## [0.29.0] - 2026-12-25

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.29.0`.

### Added

- `clean` tells you when a newer diskcleaner is out, with the `go install`
  command for it, before the steps and again at the end, on lines that start
  with `NEWER`. It asks proxy.golang.org at most every six hours, waits no
  longer than three seconds, and keeps the answer in `latest` next to the lock
  (`~/.local/state/diskcleaner`, or under `$XDG_STATE_HOME`). Without an answer
  it says nothing, cleans as usual and asks again six hours later. A build from
  a clone of the repository counts as the release it was built on.

## [0.28.2] - 2026-12-24

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.28.2`.

### Fixed

- `gradle-caches` no longer stops a Gradle daemon that is waiting for a
  child process it started, such as the one running your tests. The daemon
  uses no CPU while it waits, so earlier versions took it for idle when they
  saw no Gradle build, for example one started from an editor they do not
  recognise. Now any child of a daemon, other than the Kotlin daemon and
  Gradle's worker daemons, keeps the caches, and the notice names that child.
  Idle worker daemons are stopped together with the Gradle and Kotlin ones.
  Only the daemons that were checked get stopped, not one that started a
  moment later.

## [0.28.1] - 2026-12-24

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.28.1`.

### Fixed

- `gradle-caches` and `robolectric-android-all` now notice a running Gradle
  build and leave it alone when the build was started by a `gradlew` or
  `gradle` script that runs Java with `-jar`, as the scripts of Gradle 9 do.
  Earlier versions did not recognise such a build. `gradle-caches` could stop
  its daemon whenever the daemon sat waiting, for tests or the network, which
  failed the build, and then remove the caches it was reading;
  `robolectric-android-all` could remove the Android jars its tests were about
  to open. A build that failed this way only needs to be run again: the caches
  and jars download again. Nothing to do beyond upgrading.

## [0.28.0] - 2026-12-03

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.28.0`.

### Added

- `unavailable-simulators`, right after `simulator-caches`, deletes the
  simulators Xcode marks unavailable, the ones `xcrun simctl delete unavailable`
  finds, such as those of an iOS version no longer installed: they cannot
  start, yet keep their apps and data on disk. The size comes from simctl
  before anything runs; with none, the step stays quiet. All of them stay
  while a runtime disk image is not ready, since the simulators of an
  installed iOS then look unavailable too, and while Simulator, DeviceHub,
  simctl or an Xcode build runs. A Mac with the Command Line Tools alone has
  no simctl, and the step is passed over there. The step deletes what cannot
  come back: the apps and data inside those simulators. With an Xcode whose
  simctl does not report the size of a simulator's data, the step frees nothing.

## [0.27.0] - 2026-12-01

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.27.0`.

### Added

- `robolectric-android-all`, right after `gradle-caches`, removes the Android
  system jars that Robolectric downloads for its tests, one folder per Android
  version, from the local Maven repository: the one `localRepository` in
  `~/.m2/settings.xml` names, else `~/.m2/repository`. The rest of that
  repository stays, libraries you published to it included. A version a
  running test has open stays, and so does everything while Gradle, Android
  Studio or IntelliJ runs. The next Robolectric run downloads what it needs.
- `emulator-images`, right after `emulator-snapshots`, frees the space inside
  the disk images of Android emulators that they no longer use, such as their
  saved quick-boot states. It rewrites each image that would shrink with the
  Android SDK's `qemu-img`, which `qemu-img compare` confirms holds the same
  data before the copy replaces the image, so installed apps, accounts and
  settings stay; the copy keeps the image's backing file, so the device is
  laid out as the emulator made it. An image is left alone while an emulator
  runs, while a process has it open, when it has a second name, and when its
  copy would not fit on the disk. The next
  start of a rewritten device is a cold boot. `emulator-images.timeout`
  (`1h`) gives up on an image that takes longer.
- A step file can now rewrite files instead of removing them: `rewrite`,
  with `needs`, `into` and `same`, as `docs/step-language.md` describes.

### Fixed

- The steps that wait for Swift package builds were skipped while any command
  had `swift-build`, `swift-package`, `swift-test` or `swift-run` anywhere in
  its arguments, such as `du` given `~/Library/Caches/swift-test`, so the
  SwiftPM cache and build output in Claude Code scratchpads stayed for as long
  as that command ran. These tools, and `xcodebuild`, are now recognized only
  as the program a process runs.

- The steps that wait for Xcode builds were skipped while any command merely
  had `xcodebuild` somewhere in its arguments, such as `du` given the folder
  `~/Library/Caches/com.apple.dt.xcodebuild`, so Xcode's DerivedData, its
  archives, the SwiftPM and simulator caches and build output in Claude Code
  scratchpads could stay for as long as that command ran. `xcodebuild` is now
  recognized only as a command's name or the last part of a path.
- The steps that wait for Xcode itself did not know the build service of
  Xcode 27, `SWBBuildService`. They now wait for it too.

## [0.26.1] - 2026-11-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.26.1`.

### Fixed

- `npm-cache` could empty npm's cache while npm was downloading packages into
  it, so that install or update could fail and had to be run again. This
  happened when the command was typed in a form npm accepts but the step did
  not know: a shortened name, such as `npm u` or `npm upd` for `npm update`
  and `npm install-cl` for `npm ci`, or a name in camelCase, such as
  `npm installTest`. The step now knows every shortened and camelCase form of
  the commands that download packages (install, ci, update, dedupe, rebuild
  and their kin) and skips while any of them runs.
- Only the wording changed here, not what the step does: the 0.26.0 notes
  said that Yarn 2 and later keep their cache inside each project, but they
  can also keep one cache that all projects share. `yarn-cache` cleans the
  cache of Yarn 1 only. When the `yarn` installed is version 2 or later, the
  step does nothing and prints nothing, and that cache stays wherever it is.

## [0.26.0] - 2026-11-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.26.0`.

### Added

- Three new steps empty the caches of package managers: `npm-cache`,
  `pip-cache` and `yarn-cache`, run in that order right after `go-cache`. Like
  every step they are on by default. Each asks its tool where its cache is and
  empties it with the tool's own command. While that tool is downloading or
  installing packages, the step removes nothing and prints a `SKIPPED` line
  saying so.
  - `npm-cache` runs `npm cache clean --force`. It skips while npm installs
    packages under any of the command's names, such as `npm install`,
    `npm ci`, `npm install-test` (short `npm it`) or `npm install-ci-test`
    (short `npm cit`). The packages that `npx` and `npm exec` run lie in
    another folder, `_npx`, which this command does not touch, so a server
    that `npm exec` keeps running does not make the step skip.
  - `pip-cache` runs `pip3 cache purge`. It skips while pip installs,
    downloads or builds a package, however pip was started: `pip3 install`,
    `pip3.14 install`, `python3 -m pip install`, with options before the
    command or not.
  - `yarn-cache` runs `yarn cache clean`, only for Yarn 1, which keeps one
    shared cache folder with a subfolder for each of its cache formats, such
    as `v6`. The command empties all of them, and the size in the step's line
    counts all of them. Yarn 2 and later keep their cache inside each project,
    and the step leaves it alone. If Yarn 1 cannot tell where its cache is,
    the step fails with Yarn's own message and `clean` exits 1. This happens
    when `yarn-offline-mirror`, the folder Yarn copies packages to for
    installing offline, is set in `~/.yarnrc` to a folder that cannot be made.

  What these steps remove is downloaded again the next time a package is
  installed; until then, installing a package without a connection fails. To
  keep a cache, turn its step off with `--npm-cache.enabled=false`,
  `--pip-cache.enabled=false` or `--yarn-cache.enabled=false`, or in the
  config file with `enabled = false` under `[npm-cache]`, `[pip-cache]` or
  `[yarn-cache]`.

## [0.25.0] - 2026-11-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.25.0`.

The steps, their settings and their flags keep their names. What changes is
what `clean` prints, when it exits with 1, and in a few cases what it keeps or
removes. If a script reads the output or the exit status of `clean`, check it
against every item under Changed; a `clean --dry-run` before and after the
upgrade shows the difference on your machine.

### Changed

- A step prints its heading only when it prints a line below it: something it
  removes or would remove, a `SKIPPED` line, or a failure. The heading is a
  label followed by the folder the step works in, with symbolic links in its
  path resolved, or, for a step that only runs a command, such as `homebrew`,
  by what it removes. The label is now the first word of the step's name in
  capitals, so five labels change: `projects` prints `PROJECTS` (was
  `PROJECT`), `xcode-archives` `XCODE` (was `ARCHIVES`), `system-temp`
  `SYSTEM` (was `TEMP`), `code-sign-clones` `CODE` (was `CLONES`) and
  `claude-scratchpads` `CLAUDE` (was `SCRATCH`). Two pairs now share a label,
  `XCODE` for `xcode-derived-data` and `xcode-archives`, `CLAUDE` for
  `claude-logs` and `claude-scratchpads`; the folder after it tells them
  apart. `projects` prints one heading for each folder in `project-dirs`,
  where it printed one for each repository.
- Something kept only because it is younger than its age setting is no longer
  printed as a `SKIPPED` line; it is still kept. `system-temp` no longer
  prints a line such as `/private/tmp: 413 files younger than 3 days`.
  Something kept for any other reason is still printed: a file a process has
  open, a file Git tracks, a socket, a mounted volume, a simulator that is
  running.
- `xcode-archives`, `emulator-snapshots` and `claude-scratchpads` check
  whether their tool is running, and `simulator-caches` whether each simulator
  is shut down, only after they have found something to remove, and print
  their `SKIPPED` line only then. With nothing to remove, a running Xcode or
  emulator, a Swift build or a booted simulator is no longer mentioned by
  these steps. `simulator-caches` still checks first, as before, whether Xcode
  is building or Simulator is open.
- When a step runs a command, its `RUN` line is printed after the command
  finishes and gives the space freed: the size `brew cleanup` reports for
  `homebrew`, and for the other steps how much the folder the command cleans
  shrank. The pruning of Git LFS objects is printed like any other command,
  `RUN git -C <repository> lfs prune --verify-remote` in a run, with how much
  the repository's `.git/lfs` shrank, and `WOULD RUN …` in a dry run, with the
  size Git LFS says it would free.
- A folder listed in `project-dirs` that does not exist is reported as a
  failure, so `clean` exits 1, and the other folders are still cleaned.
  Before, `clean` did not start and exited 2.
- If a step's folder is `/`, your home folder or a folder that contains your
  home folder, the whole step stops, its other folders included, and is
  reported as a failure, so `clean` exits 1. Unlike a missing folder, such a
  folder means something is set wrong, so `projects` does not go on with the
  rest of `project-dirs`. Only something you set can name such a folder:
  `project-dirs`; the environment variables `GRADLE_USER_HOME`,
  `ANDROID_AVD_HOME`, `ANDROID_USER_HOME`, `CLAUDE_CONFIG_DIR` or `CODEX_HOME`;
  Go's `GOCACHE` or `GOMODCACHE`; or a custom DerivedData folder in Xcode.
- In every step, a folder that contains a mounted volume, such as an opened
  disk image, is kept.
- A symbolic link found inside a folder being cleaned is neither followed nor
  removed. An Android virtual device stored elsewhere and linked into
  `~/.android/avd` therefore keeps its saved states, and the link stays. A
  step's own folder may itself be a link. `gradle-caches` and `swiftpm-cache`
  remove their folder whole, so if `~/.gradle/caches` is a link to another
  disk, only the link goes and the caches on that disk stay, as before. The
  steps that remove what they find inside their folder follow that one link.
- Every age setting means the same in every step: something stays while its
  age is at most the setting. Before, a session log or an Xcode archive
  exactly as old as `min-age` was removed; now it stays one run longer.
  An age setting of `0` keeps nothing for its age, not even a file whose
  modification time lies in the future.
- A temporary file left by `git fetch` or `git repack` now counts as open
  whichever of its names a process opened it by, as build output does; before,
  `lsof` was asked about the one name `diskcleaner` found. If `lsof` fails or
  does not answer in time, `projects` removes nothing more and `clean` exits 1.

### Fixed

- Build output, `node_modules` or a Git temporary file in use could be
  removed when a folder in `project-dirs` was written in another letter case
  than it has on disk, such as `~/developer` for `~/Developer`. It is now kept
  whatever case the setting uses.
- A copy of Chrome that a running Chrome was started from could be removed.
  Chrome makes such a copy, `code_sign_clone`, when it starts, and the
  copy's program file is a hard link to the one in `/Applications`: one file
  under two names. Which of the two a running Chrome was started from cannot be
  told, so a copy is now kept while any running Chrome uses that one file,
  under either name; once Chrome quits or updates, the next `clean` removes it.

## [0.24.0] - 2026-11-23

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.24.0`.

### Added

- A new step, `emulator-snapshots`, on by default like every step. An Android
  emulator saves a copy of its memory when it closes so that it can resume
  quickly next time; each copy takes several gigabytes. The step deletes these
  copies, and nothing else:
  - Each virtual device keeps its own disk, so the apps installed in it, the
    accounts signed in and its settings stay.
  - The next start of that emulator takes longer, because it boots from scratch.
    A new copy is saved when it closes, unless it was started with
    `-no-snapshot-save`.
  - While any emulator runs, the step deletes nothing and prints a `SKIPPED`
    line; `clean` still exits 0.
  - The devices are looked for in `ANDROID_AVD_HOME` when it is set, otherwise
    in `ANDROID_USER_HOME/avd`, otherwise in `~/.android/avd`: one folder, the
    first that applies.
  - `diskcleaner clean --dry-run --only emulator-snapshots` shows what it would
    delete. To keep the copies, set `enabled = false` under
    `[emulator-snapshots]`.

## [0.23.0] - 2026-11-19

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.23.0`.

### Changed

- `system-temp` now applies the rule macOS itself uses in `/private/tmp`, to
  files and folders owned by the user running diskcleaner. It permanently
  deletes every regular file, at any depth and of any size, whose last access,
  last write and last status change are all more than 3 days old, and every
  folder that is empty and was not modified for 3 days. Previously it deleted
  only top-level entries larger than 1 MB and written over an hour ago, so a
  large file used yesterday went and thousands of small old files stayed.
  A file used within 3 days now stays, even when large. The step no longer
  follows `min-age`: its 3 days are fixed, as in macOS.
- `system-temp` still keeps sockets, symbolic links, files a process has open,
  and at the top of `/private/tmp` the names starting with a dot and the
  `claude-*` folders. It also keeps the names macOS keeps: `.X*-lock`,
  `.X11-unix`, `.ICE-unix`, `.font-unix`, `.XIM-unix`, `quota.user`,
  `quota.group` and `.vfs_rsrc_streams_*`, with everything in them. Listing files does not count as access, so the scan itself
  resets no clock. Under `--dry-run` it lists what would go; to turn the step
  off, set `enabled = false` under `[system-temp]`.
- `system-temp` reports, as one `SKIPPED` line, how many files it kept for
  being used within 3 days. A folder whose files this run deleted was just
  modified, so it goes, if still empty, on a run at least 3 days later.
- `system-temp` skips every mounted volume and everything in it. It learns the
  mount points from the system's mount table without asking the volumes, so a
  volume that stopped answering cannot stall the run.
- The steps that check open files with `lsof` (`projects`, `temp-leftovers`,
  `system-temp`, `code-sign-clones`, `claude-logs`, `codex-logs`) keep working
  while a process is stuck exiting, as one reading a stalled file system can
  be. Asking `lsof` about such a process hung `lsof` for good, so every run
  hung. Now `lsof` skips the open files of processes that are exiting or are
  zombies, which can no longer use any file.
- If `lsof` still does not exit 5 seconds after its 30-second timeout, even
  after being killed, the step gives up instead of hanging the whole run: it
  deletes nothing, other steps go on, and `clean` exits 1, as for any failed
  step.

### Removed

- The `system-temp.min-size` setting; there is no size limit any more. Delete
  it from your config file and command line, or `clean` refuses to run with an
  unknown setting. A set `DISKCLEANER_SYSTEM_TMP_MIN_KB` variable now stops
  `clean` with "no longer a setting", like the other old variables.

## [0.22.1] - 2026-11-17

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.22.1`.

### Fixed

- `go-cache` checks for running Go commands again before emptying each cache,
  after measuring its size. Previously it checked only once, before preparing
  either cache, so a build started during that work could lose required files.
  A detected command or failed process check now keeps that cache. Go can
  still start after the check or during deletion. Before cleanup, tell everyone
  using the machine to defer new Go commands until `clean` finishes, and wait
  for running Go commands to finish.

## [0.22.0] - 2026-11-16

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.22.0`.

### Added

- `simulator-caches` also removes the lock-screen wallpaper snapshots a shut-down
  simulator keeps in `Library/Application Support/PRBPosterExtensionDataStore`. iOS
  writes them and never prunes them: one iPad simulator held 13 GiB. The simulator
  shows its default wallpaper afterwards; apps and their data are kept.

## [0.21.1] - 2026-11-16

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.21.1`.

### Fixed

- `projects` no longer runs `git lfs prune` in a repository whose local LFS store holds
  no objects, as in a clone that keeps only the pointer files. There was nothing to
  prune, yet `--verify-remote` walked every object of the history, and in a large
  repository it ran into `projects.lfs-timeout` and reported a failure on every
  `clean`.

## [0.21.0] - 2026-11-12

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.21.0`.

This release changes what a plain `diskcleaner clean` deletes. `clean` works in
named steps, one per kind of leftover. In 0.20.x six steps were off unless you
turned them on; from 0.21.0 they run by default again, and what they delete
cannot be restored:

| Step | Deletes |
|---|---|
| `homebrew` | old versions of installed Homebrew formulae and casks, and their downloads |
| `xcode-archives` | Xcode archives older than 15 days, except the newest of each app |
| `system-temp` | your files larger than 1 MB in `/private/tmp` |
| `ide-old-versions` | settings, caches and logs of JetBrains IDE and Android Studio versions older than the installed one |
| `claude-logs` | Claude Code session logs older than 20 days; those sessions can no longer be resumed |
| `codex-logs` | Codex session logs older than 20 days; those sessions can no longer be resumed |

To keep a step from running, add to `~/.config/diskcleaner.toml`, creating the
file if it does not exist:

```toml
[homebrew]
enabled = false
```

or pass `--homebrew.enabled=false` (with that step's name) on the command line.
Run `diskcleaner clean --dry-run` first: it lists every path it would delete
and deletes nothing.

If your `diskcleaner.toml` has a `[simulator-data]` section, delete it: that
step no longer exists, and while the section is there `clean` refuses to start
and deletes nothing.

### Added

- The `projects` step also deletes Python's `__pycache__` folders anywhere in a
  project, virtual environments included, but not inside `node_modules` or
  Swift's `.build` folders. Python writes them again the next time it runs.

### Changed

- The `projects` step is much faster on a repository with thousands of
  `__pycache__` or build folders to delete: such a repository now takes
  seconds.
- The six steps in the table above run by default again, as they did before
  0.20.0. With them off, a plain `clean` left tens of gigabytes of old
  versions, archives and logs on the disk. `diskcleaner --help` marks them
  `(cannot be undone)`.

### Removed

- The `simulator-data` step, which erased the installed apps and their data
  from iOS simulators that had not been used for 3 days. A simulator left
  unused for days may still hold an app someone is testing. To erase one when
  you no longer need it, run `xcrun simctl erase "<simulator name>"`. The
  `simulator-caches` step stays: it deletes only Core ML caches of shut-down
  simulators, which they build again, and never apps or their data.

## [0.20.1] - 2026-11-10

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.20.1`; nothing
else to change.

### Fixed

- `clean` no longer hangs for hours on a large repository that uses Git LFS:
  checking which LFS files the server already has could run without end. After
  `projects.lfs-timeout` (`10m` by default) it skips that repository, reports
  it as `FAILED` and goes on with the rest.

## [0.20.0] - 2026-11-10

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.20.0`.

Before you upgrade, unset every `DISKCLEANER_*` variable wherever `clean` runs,
a scheduled run included: a run that finds one stops with status 2 and says
what to write instead. After upgrading, `clean` no longer deletes old
Homebrew versions, Xcode archives, simulator data, files in `/private/tmp`,
old IDE data or session logs until you turn those steps on; `clean --dry-run`
lists each as `OFF` with what it would free. Run `diskcleaner clean --dry-run`
and `diskcleaner config` to see the new behaviour. 0.19 kept its lock file in
`~/.diskcleaner.lock`; delete that file once no 0.19 is running anywhere.

### Added

- Settings live in `~/.config/diskcleaner.toml` (`$XDG_CONFIG_HOME`,
  `--config FILE`), and each is also a flag of `clean` and `config`, such as
  `--xcode-archives.min-age=30d`. `diskcleaner config` prints every setting,
  its value and whether it came from the default, the file or a flag.
- `project-dirs`: the folders whose subfolders are Git repositories, by default
  those of `~/Developer`, `~/Projects`, `~/src`, `~/code`, `~/GolandProjects`,
  `~/IdeaProjects` and `~/AndroidStudioProjects` that exist.
- `<step>.enabled` for every step; `clean --only` and `--skip` choose among the
  steps that are on.
- `min-free`: `clean` exits with 4 when less than this is free after it, and no
  path failed.
- When another `clean` holds the lock, the message names its pid and start.

### Changed

- The steps that delete what cannot be undone are off by default: `homebrew`,
  `xcode-archives`, `system-temp`, `ide-old-versions`, `simulator-data`,
  `claude-logs` and `codex-logs`.
- `projects` covers every folder of `project-dirs` and also removes a project's
  `node_modules` when a lockfile (`package-lock.json` and the like) lets it be
  reinstalled exactly; the separate `node-modules` step is gone.
- An age is a duration, and a step removes what is at least that old: an Xcode
  archive goes at 15 days as before, a session log at 20 days rather than 21.
- The lock moved from `~/.diskcleaner.lock` to
  `~/.local/state/diskcleaner/lock`.
- Where a tool says where its data is, diskcleaner asks it: Xcode's own
  DerivedData location, `CLAUDE_CONFIG_DIR` and `CODEX_HOME`. If you set your
  own DerivedData folder in Xcode settings, `clean` removes only Xcode's build
  folders there and leaves your other files, listing them as `SKIPPED`.

### Removed

- `run STEP` (use `clean --only STEP`), `check` (use `config`) and
  `--git-tmp-now` (use `--projects.git-tmp-min-age=0`).
- Every `DISKCLEANER_*` variable. Ages, sizes and timeouts are settings now;
  the folders of each tool and the process names `clean` uses to see that a
  tool is running are no longer configurable.

## [0.19.0] - 2026-11-10

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.19.0`.

### Added

- `--git-tmp-now` for `clean` and `run`: the temporary files of a dead
  `git fetch` or `git repack`, in `projects` and in `node-modules`, are removed
  however recently they were written, instead of after
  `DISKCLEANER_GIT_TMP_MINUTES` (60). It is meant for a full disk: three fetches
  that died on a full disk had left 9.6 GB of `tmp_pack_*` written minutes
  before. A file that a process of yours holds, or that a running `git repack`
  writes, still stays; a git run by another user, such as `sudo git`, was
  guarded only by the age and is not guarded with this flag.

## [0.18.0] - 2026-11-04

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.18.0`.

After upgrading, `diskcleaner clean` also deletes your old Xcode archives, as
described below, and they do not come back. Before you upgrade, set the
environment variables below wherever `clean` runs, a scheduled run included, if
you keep archives longer, and copy the debug symbols you still need. After
upgrading, run `diskcleaner clean --dry-run` to see the list.

### Added

- New step `xcode-archives`, which `clean` runs after `xcode-derived-data` and
  `diskcleaner run xcode-archives` runs alone. It looks at the `.xcarchive`
  folders straight in `~/Library/Developer/Xcode/Archives`, or in the folder
  named by `DISKCLEANER_XCODE_ARCHIVES`, and in the folders there named by a date
  (`2026-11-04`), as Xcode makes them, and deletes them for good, not into the
  Trash. The dated folders themselves stay, even when empty. To keep an archive
  for good, move it into a folder there whose name is not a date, such as
  `Keep`: the step never looks inside one.
  - The app of an archive is the `CFBundleIdentifier` in its `Info.plist`, or
    the `Name` there when it has none. One identifier is one app, so iOS and
    macOS archives of an app that shares an identifier count together.
  - In each app the newest archives by the `CreationDate` in `Info.plist` stay
    whatever their age: one by default, `DISKCLEANER_XCODE_ARCHIVE_KEEP` sets
    how many.
  - Of the rest, an archive whose `CreationDate` is
    `DISKCLEANER_XCODE_ARCHIVE_DAYS` whole days ago or less (14) stays, and an
    older one goes. Age counts whole 24-hour periods: an archive made on
    1 November at 10:00 stays until 16 November at 09:59 and goes from 10:00. Both take a whole number above zero; any other value stops
    `clean` and `run` before anything is deleted. There is no switch to turn
    the step off: `DISKCLEANER_XCODE_ARCHIVE_DAYS=3650` keeps archives for ten
    years.
  - An archive with no readable `Info.plist`, `CreationDate` or app stays, and
    every run reports it as a failure (exit status 1) until you delete or fix
    that archive yourself.
  - The archive step deletes nothing while Xcode, `xcodebuild` or
    `XCBBuildService` runs and prints a `SKIPPED` line instead; the other steps of
    `clean` go on. An upload from another program, such
    as Transporter, after Xcode has quit is not noticed.
- A deleted archive takes with it the build as it was signed, ready to export
  or upload again, and its debug symbols (dSYMs). A build made again from the
  same commit has different symbols and cannot read the crash reports of the
  build people run. App Store Connect has the symbols only if they were
  included in the upload, and Crashlytics only if its upload step ran, so copy
  the `dSYMs` folder of an archive elsewhere first if neither has them.

## [0.17.1] - 2026-10-28

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.17.1`.

### Changed

- `temp-leftovers`, `system-temp`, `claude-logs`, `codex-logs` and
  `code-sign-clones` ask `lsof` differently, and never more often than
  before. Before, each call named the files to check, up to 200 of them,
  so one folder of thousands of files took dozens of calls. Now each call
  takes the list of every file your processes have open (about half a
  second on a developer's Mac) and the step looks its paths up in it. A
  fresh list is taken right before each removal decision:
  - `temp-leftovers`, `system-temp`: one call for each folder or file
    found directly in the temporary folder, where before it was at least
    one;
  - `code-sign-clones`: one call for each Chrome copy, as before;
  - `claude-logs`, `codex-logs`: one call for each 50 logs about to be
    removed, as before.
- What stays the same: a file or folder counts as open if one of your
  processes has it or something inside it open, or works inside it (as
  before, `lsof` run by you does not see other users' files). When `lsof`
  fails, prints a warning or does not answer within 30 seconds, the item
  stays and the step fails, as it already did in these steps. What the
  steps keep and delete does not change.

## [0.17.0] - 2026-10-28

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.17.0`.

### Fixed

- `projects` deleted the output of a build that was still running, so the
  build failed or had to compile everything again. Now a SwiftPM `.build`, a
  Gradle `build` folder or an `.apk`/`.aab` file stays when it is in use:
  - it, or anything in a folder at any depth, was modified within
    `DISKCLEANER_TMP_MINUTES` minutes (an environment variable, 60 by
    default, shared with `temp-leftovers`, `system-temp` and
    `code-sign-clones`);
  - or `lsof` shows one of your processes with it or a file in it open, or
    with its current folder in it, such as a shell or a dev server.
- Each item kept this way gets a `SKIPPED` line naming the reason, and the
  rest of the step goes on.
- If `lsof` fails, prints any warning or does not answer within 30 seconds,
  that one item stays and gets a `FAILED` line; the other items and steps
  still run, and the run ends with exit status 1.
- `node-modules` deleted a `node_modules` folder while `npm install` was
  still writing it. It now keeps such a folder by the same check.

## [0.16.0] - 2026-10-28

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.16.0`.

After upgrading, `diskcleaner clean` also deletes some of your files and
folders in `/private/tmp`, as described below. Run
`diskcleaner clean --dry-run` first to see the list.

### Added

- New step `system-temp`. Copies, dumps and downloads that programs and agents
  put straight into `/private/tmp` stayed there until macOS removed them days
  later, and no step looked at them. The step deletes a file or folder of
  yours there that takes at least 1 MB on disk, that nothing wrote within an hour,
  that neither is nor holds a socket or a mounted volume, and that no process
  has open, together with everything in it. Smaller entries stay, because the
  lock and pid files of running programs weigh a few bytes. Other users'
  entries, symbolic links and every name starting with a dot (such as the
  lock files of PostgreSQL) stay too, and so do the `claude-*` folders of
  Claude Code sessions. A Chrome profile kept in `/private/tmp` goes on the
  first `clean` that runs more than an hour after Chrome closed.

### Fixed

- `temp-leftovers` no longer fails when a `go-build` folder disappears while
  the step looks into it. The `go` command that made the folder removed it
  itself, so there is nothing left to remove.
- `temp-leftovers` keeps a folder with a socket or a mounted volume in it.

## [0.15.0] - 2026-10-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.15.0`.

After upgrading, `diskcleaner clean` also deletes data that upgrades of your
IDEs left behind. Run `diskcleaner clean --dry-run` first to see the list.

### Added

- New step `ide-old-versions`. An upgrade of an IDE leaves the old version's
  data behind. The step deletes it for two families of IDEs:
  - IDEs built on the IntelliJ platform, such as GoLand, PyCharm and Android
    Studio: the settings, caches and logs of a version older than the
    installed one, such as the folder
    `~/Library/Application Support/JetBrains/GoLand2025.3`. These are deleted
    for good, not moved to the Trash;
  - VS Code and its forks, such as Cursor: the folders under
    `~/Library/Application Support/Code/CachedData` that belong to versions
    no longer installed. The editor rebuilds this cache when needed.
- What stays:
  - the data of every version that is installed, including two versions of
    one IDE side by side;
  - everything of an IDE that is not installed at all;
  - the old data until the newly installed version has been started once,
    so it has had the chance to copy the old settings.
- "Installed" means a copy is in `/Applications`, `~/Applications`, the
  JetBrains Toolbox apps folder, or anywhere Spotlight has indexed, such as
  `~/Downloads`. A copy on a disk Spotlight does not index is not seen. If
  the Spotlight search fails or finds no apps at all, the step deletes
  nothing.

## [0.14.1] - 2026-10-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.14.1`.

### Fixed

- On any system but macOS, 0.14.0 stopped every `clean`, `run` and `check`
  with exit status 2 before doing anything, because the new steps
  `temp-leftovers` and `code-sign-clones` could not find the macOS
  temporary folder. There they now do nothing, like the other macOS-only
  steps.

## [0.14.0] - 2026-10-26

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.14.0`.

After upgrading, `diskcleaner clean` deletes two more kinds of leftovers on
your Mac, leaving alone anything a running program has open. Run
`diskcleaner clean --dry-run` first to see the list. No settings need to
change.

### Added

- New step `temp-leftovers`. When a `go build`, `go test` or `go run` is
  killed, Go leaves its work folder behind: `go-build…` or `go-link-…`.
  Exporting an Xcode archive for upload can leave an `XcodeDistPipeline.…`
  folder. The step deletes these folders from your user temporary folder in
  `/var/folders`. A folder is kept if anything in it changed in the last hour,
  or if a running program has a file in it open.
- New step `code-sign-clones`. Each time Google Chrome starts on macOS, it
  copies itself, a few gigabytes, into
  `/var/folders/…/X/com.google.Chrome.code_sign_clone`. Chrome deletes the
  copy when it quits normally, but not after a crash, a forced quit or a
  restart for an update. The step deletes these copies, and those of other
  apps that make such copies in the same `X` folder. A copy is kept if a
  running program was started from it, if it was made in the last hour, or
  if the step cannot find the app's program inside it to check.
- Every `clean` and `clean --dry-run` runs both; each also runs alone with
  `diskcleaner run temp-leftovers` or `diskcleaner run code-sign-clones`.
  `DISKCLEANER_TMP_MINUTES` changes the hour for both; `README.md` lists the
  other settings.

### Fixed

- The steps that delete old Claude Code and Codex session logs,
  `claude-logs` and `codex-logs`, reported `FAILED` and deleted no further
  logs whenever some of the old logs were still open. Now they keep the open
  logs and delete the rest.

## [0.13.1] - 2026-10-22

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.13.1`.

### Fixed

- `simulator-data` no longer erases the same simulator on every run. Erasing
  keeps the simulator's old last-boot date, so 0.13.0 erased it again each
  time, and `--dry-run` listed it as about 17 MiB to free. A simulator not
  booted since it was created or erased is now left alone with a `SKIPPED`
  line; once booted again, it is erased three days after its last boot as
  before.

## [0.13.0] - 2026-10-22

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.13.0`.

After upgrading, `diskcleaner clean` deletes more than before: old Homebrew
versions with every Homebrew download, and iOS simulators not booted for
three days are reset to new, losing their apps and app data. Run
`diskcleaner clean --dry-run` first to see the list. Neither can be undone.

### Added

- A new step, `homebrew`, runs `brew cleanup --prune=all`. Besides the old
  versions of formulae and casks that a plain `brew cleanup` removes, it
  deletes every cached download, however recent. After it an older version of
  a formula is no longer on the disk to go back to, and the next install
  downloads its bottle again. `clean` runs it right after `go-cache`; run it
  alone with `diskcleaner run homebrew`. It does nothing without `brew` on the
  `PATH`. While another `brew` runs it is skipped with a `SKIPPED` line, which
  does not change the exit status. `DISKCLEANER_BREW_TIMEOUT` (default 900) is
  how many seconds the cleanup may take; past that `brew` is stopped and the
  step is a failure, so `clean` exits 1 after running the remaining steps. It
  must be a whole number above zero; any other value stops `clean` and `run`
  before anything is deleted.
- A new step, `simulator-data`, runs `xcrun simctl erase` on each shut-down
  iOS simulator whose last boot (`lastUsedAt` in its `device.plist`) is more
  than three days old: 3 days and 1 second is erased, exactly 3 days is kept.
  The simulator stays in Xcode's list, but every app installed on it, its
  data and settings are gone, as on a new simulator. Booted simulators,
  simulators never booted, and all simulators while Simulator, `simctl` or an
  Xcode build run are left alone with a `SKIPPED` line. `clean` runs it right
  before `simulator-caches`. `DISKCLEANER_SIMULATOR_IDLE_DAYS` (default 3)
  sets the number of days. It must be a whole number above zero; any other
  value stops `clean` and `run` before anything is deleted. There is no switch
  to turn the step off: to keep simulators much longer, set
  `DISKCLEANER_SIMULATOR_IDLE_DAYS=3650`.

## [0.12.0] - 2026-10-20

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.12.0`.

After upgrading, `diskcleaner clean` deletes more than before: Codex session
logs, and Claude Code session logs 21 to 30 days old. Run
`diskcleaner clean --dry-run` first to see the list.

### Added

- A new step, `codex-logs`, deletes Codex session logs: the `*.jsonl` files
  under `~/.codex/sessions` not modified for 21 days or more. A file 20 days
  and 23 hours old stays. `clean` runs it right after `claude-logs`; run it
  alone with `diskcleaner run codex-logs`. The files are deleted, not moved to
  the Trash, and Codex can no longer resume those sessions.
- Environment variables set the step up. `DISKCLEANER_CODEX_LOG_DAYS`
  (default 20) is the age in whole days that a log may reach and still stay,
  so `30` deletes logs 31 days old or more. It must be a whole number above
  zero; any other value stops `clean` and `run` before anything is deleted.
  `DISKCLEANER_CODEX_SESSIONS` replaces `~/.codex/sessions` as the folder
  searched, subfolders included. There is no switch to turn the step off: to
  keep the logs much longer, set `DISKCLEANER_CODEX_LOG_DAYS=3650`.

### Changed

- `claude-logs` keeps 20 whole days of Claude Code session logs instead of
  30, so the next `clean` or `diskcleaner run claude-logs` also deletes the
  logs 21 to 30 days old. To keep 30 days, set the environment variable
  `DISKCLEANER_CLAUDE_LOG_DAYS=30`.

### Fixed

- `claude-logs`, and the new `codex-logs`, now check each old log again just
  before deleting it, so a session resumed while the cleanup runs is less
  likely to lose its log, though not fully protected. A log that has been
  written to since the step listed it stays, and so does one that `lsof`
  shows open at that check; both are listed as `SKIPPED`. A session that
  opens an old log after that check and before the deletion, without writing
  to it, can still lose it. When `lsof` does not answer within 30 seconds, or
  prints a warning, the step deletes no further logs, keeps the ones already
  deleted, and reports `FAILED`, which makes the exit status 1; the other
  steps of `clean` still run.

## [0.11.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.11.0`. What
each step deletes and keeps is as in 0.10.0, whether run alone or by `clean`.

### Added

- `diskcleaner clean [--dry-run]` runs every step, in this order: `projects`,
  `gradle-caches`, `docker-images`, `go-cache`, `swiftpm-cache`,
  `xcode-derived-data`, `simulator-caches`, `claude-logs`,
  `claude-scratchpads`, `node-modules`. It asks for no confirmation, so run
  it with `--dry-run` first. Any other argument, `--report` included, prints
  the usage and exits with status 2.
  - Before anything else it checks the settings of every step, the same
    check as `diskcleaner check`: a wrong one, such as
    `DISKCLEANER_GIT_TMP_MINUTES=1.5` or a missing `DISKCLEANER_REPOS_DIR`,
    or no home folder, prints the problem and exits with status 2; nothing is
    deleted.
  - One `clean` at a time: while one runs, a second exits with status 3 and
    `another cleanup is already running`. The lock is the file
    `~/.diskcleaner.lock` (`DISKCLEANER_LOCK` names another). The file is
    never deleted, and a run that crashes or is killed frees it on its own,
    so there is no stale lock to remove. On a disk too full to create the
    file, `clean` prints `The disk is full, so the lock
    /Users/you/.diskcleaner.lock cannot be made; running without it.` and
    runs; do not start a second `clean` then, as nothing stops it.
  - A path that an earlier step removed, or with `--dry-run` listed as
    `WOULD REMOVE`, is skipped silently by later steps, with everything inside
    it: a `node_modules` inside a Swift `.build` that `projects` removes is
    neither removed again nor counted twice.
  - At the end it prints `Removed N paths; freed approximately X.` and
    `Free on the disk of <home folder>: X.`; with `--dry-run`, `Would remove
    N paths and free approximately X.` and `Nothing was removed.` instead.
  - Exit status: 0 when nothing failed; 1 when anything failed, after every
    `FAILED` line is printed once more under `N failure(s):`; 2 and 3 as
    above. A `SKIPPED` line is not a failure.
- `diskcleaner run STEP` takes no lock. Running one while `clean` runs can
  make both work on the same files: one may fail on what the other already
  deleted, and the totals of each count it.

### Changed

- `diskcleaner` with no arguments lists the steps in the order `clean` runs
  them.

## [0.10.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.10.0`; the
steps added in earlier versions work as in 0.9.0.

### Added

- `diskcleaner run node-modules` cleans Node projects at any depth below
  `~/GolandProjects` (set `DISKCLEANER_NODE_DIR` if yours live elsewhere). It
  first prints `NODE` and the folder it cleans, then:
  - deletes a `node_modules` folder, with everything in it (including any
    `node_modules` nested inside), when a lockfile can rebuild it: a
    `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock` or
    `pnpm-lock.yaml` in the folder that holds it, or in any folder above it,
    up to and including `~/GolandProjects`, that is a workspace root (has a
    `pnpm-workspace.yaml`, or `"workspaces"` in its `package.json`);
  - deletes temporary files that an interrupted `git fetch` or `git repack`
    left in `.git/objects` of each Git repository directly inside
    `~/GolandProjects` (a repository deeper down keeps them), when the file was
    last modified more than 60 minutes ago, the `git repack` that writes it
    has ended, and `lsof` sees none of your processes holding it within 30
    seconds;
  - when you point `DISKCLEANER_REPOS_DIR` (the folder of the `projects`
    step, `~/Developer` by default) at the same folder, this step skips the
    Git temporary files silently, since `projects` cleans the same ones;
  - cost: each project needs `npm install` (or yarn, pnpm) again. A reinstall
    cannot bring back packages you installed with `--no-save`, packages
    removed from their registry since, or packages from a registry you can no
    longer reach. It does not check whether `npm install` is running, so do
    not run it during one;
  - keeps, with a `SKIPPED` line and exit status 0: a `node_modules` with no
    lockfile, a `node_modules` holding a file Git tracks, and a Git temporary
    file that is too young, still written or still open;
  - keeps, with a `SKIPPED` and a `FAILED` line and exit status 1: a path for
    which `git` fails to say whether it tracks files, for example because it
    refuses a repository you do not own; the `FAILED` line quotes `git`, and
    fixing what it says lets the next run delete the path;
  - a missing `~/GolandProjects` is passed over silently;
  - failures, exit status 1, after which everything else is still cleaned: a
    folder it cannot read, `lsof` exiting with an error, `lsof` giving no
    answer within 30 seconds;
  - `--dry-run`: prints `WOULD REMOVE` lines and deletes nothing; it still
    asks `git` and `lsof`;
  - `--report FILE`: `count` is the folders and files deleted, `kb` the KiB
    freed; with `--dry-run`, what would be;
  - settings: `DISKCLEANER_NODE_DIR` replaces `~/GolandProjects`,
    `DISKCLEANER_GIT_TMP_MINUTES` the 60 minutes,
    `DISKCLEANER_GIT_LSOF_TIMEOUT` the 30 seconds; a value that is not a
    whole number above zero gives exit status 2 before anything is deleted.

### Changed

- `projects` with a relative `DISKCLEANER_REPOS_DIR` now prints absolute
  paths; what it deletes is the same.

## [0.9.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.9.0`; the
steps added in earlier versions work as in 0.8.0.

### Added

- `diskcleaner run projects` cleans each Git repository directly inside
  `~/Developer` (not deeper; other folders there are passed over silently),
  printing a `PROJECT` line for each:
  - deletes `.build` next to a `Package.swift`, Gradle `build` next to a
    `build.gradle(.kts)` or `settings.gradle(.kts)`, and `.apk` and `.aab`
    files in a repository with a `gradlew`;
  - deletes temporary files a dead `git fetch` or `git repack` left in
    `.git/objects`: last modified more than 60 minutes ago, not written by a
    `git repack` that is still running, and not held open by any of your own
    processes according to `lsof` (other users' processes are not seen);
  - prunes Git LFS objects with `git lfs prune --verify-remote`, so only
    objects the remote has go;
  - cost: the next build of each project starts from scratch. It does not
    check whether a build is running, so do not run it during one;
  - keeps with a `SKIPPED` line and exit status 0: a `.build` with no
    `Package.swift`, a younger or still open temporary file, a folder or file
    holding something Git tracks; a `build` with no Gradle file next to it is
    kept silently;
  - keeps with a `SKIPPED` and a `FAILED` line, exit status 1: a path Git
    cannot answer for;
  - failures, exit status 1, after which the other repositories are still
    cleaned: `lsof` that errs or gives no answer within 30 seconds, `git-lfs`
    missing while a repository uses LFS, a folder it cannot read;
  - `--dry-run`: `WOULD REMOVE` and `WOULD PRUNE` lines with the size Git LFS
    reports, deletes nothing (it still asks `lsof` and `git lfs`);
  - `--report FILE`: `count` is the folders and files deleted plus one per
    repository whose prune succeeded, `kb` the space freed; with `--dry-run`,
    what would be;
  - settings: `DISKCLEANER_REPOS_DIR` replaces `~/Developer` (a missing folder
    gives exit status 2), `DISKCLEANER_GIT_TMP_MINUTES` the 60 minutes,
    `DISKCLEANER_GIT_LSOF_TIMEOUT` the 30 seconds.

### Fixed

- Wording only: the 0.7.0 and 0.8.0 entries below now say that a path Git
  cannot answer for is kept as a failure with exit status 1; before this
  release they said exit status 0. The program always did the former.

## [0.8.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.8.0`; the
steps added in earlier versions work as in 0.7.0.

### Added

- `diskcleaner run claude-scratchpads` deletes build output that Claude Code
  agents leave in their session scratchpads:
  - where: `scratchpad` folders under `/private/tmp/claude-<uid>`;
  - which: Xcode build output (`Build`, `Index.noindex`, `ModuleCache.noindex`,
    `SourcePackages`) next to a `Build/Intermediates.noindex`; the `checkouts`
    and `repositories` of a Swift package next to a `workspace-state.json`;
    `.build` next to a `Package.swift`;
  - prints a `REMOVE` line for each folder it deletes;
  - keeps silently: the folders these sit in and every other file;
  - keeps with a `SKIPPED` line and exit status 0:
    - a `.build` with no `Package.swift` next to it (any `.build` inside that
      one stays too, silently); Xcode and package caches inside such a
      `.build` are still deleted;
    - a path holding any file Git tracks;
  - keeps a path where Git cannot say whether it tracks a file, with a
    `SKIPPED` and a `FAILED` line and exit status 1;
  - cost: the next build in that scratchpad starts from scratch, also in
    Claude Code sessions that are still open;
  - skips the whole step with a `SKIPPED` line and exit status 0 while
    `swift build`, `swift package`, `swift test`, `swift run` or `xcodebuild`
    runs; a build started after that check, or one in the Xcode app, is not
    noticed;
  - failure, exit status 1: a folder it cannot read; what it could read is
    still cleaned;
  - `--dry-run`: `WOULD REMOVE` lines, deletes nothing; `--report FILE`:
    `count` is the number of folders deleted (would be, with `--dry-run`), `kb`
    the space freed;
  - settings: `DISKCLEANER_CLAUDE_TMP` replaces `/private/tmp/claude-<uid>`,
    `DISKCLEANER_SWIFT_PROCESSES` the programs that make it skip.

## [0.7.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.7.0`; the
steps added in earlier versions work as in 0.6.0.

### Added

- `diskcleaner run claude-logs` deletes old Claude Code session logs:
  - which: `*.jsonl` files anywhere under `~/.claude/projects`, agents' logs in
    subfolders included, last modified 31 or more days ago;
  - cost: such a session can no longer be resumed;
  - keeps, with a `SKIPPED` line and exit status 0, a log inside a Git
    repository that tracks it; when Git cannot say whether it does, keeps it
    with a `SKIPPED` and a `FAILED` line and exit status 1;
  - failure, exit status 1: a folder it cannot read; the logs it could read
    are still deleted;
  - `--dry-run`: prints `WOULD REMOVE` lines, deletes nothing;
  - `--report FILE`: `count` is the number of logs deleted, `kb` the space
    freed;
  - settings: `DISKCLEANER_CLAUDE_PROJECTS` replaces the folder,
    `DISKCLEANER_CLAUDE_LOG_DAYS` the 30 days; a day count that is not a whole
    number above zero gives exit status 2 before anything is deleted.

## [0.6.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.6.0`; the
steps added in earlier versions work as in 0.5.0.

### Added

- `diskcleaner run gradle-caches` deletes the Gradle caches folder:
  - which: `~/.gradle/caches`, or `caches` inside `GRADLE_USER_HOME`;
  - cost: the next Gradle build downloads and builds them again, slower and
    online;
  - skips with a `SKIPPED` line and exit status 0: while a Gradle build,
    Android Studio or IntelliJ IDEA runs, or while a Gradle or Kotlin background
    process (daemon) used any CPU time in a two-second check;
  - otherwise stops the idle daemons with `SIGTERM` (a `STOP` line); Gradle
    starts them again on the next build;
  - failure, exit status 1: daemons still running ten seconds later; the
    folder is kept;
  - `--dry-run`: prints `WOULD STOP` and `WOULD REMOVE`, changes nothing;
  - `--report FILE`: `count` is 1 when the folder was deleted, `kb` the space
    freed;
  - settings: `DISKCLEANER_GRADLE_CLIENTS` and `DISKCLEANER_GRADLE_DAEMONS`
    replace the patterns of the programs it looks for.

## [0.5.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.5.0`. The steps
added in earlier versions remove the same things as in 0.4.0; the only change
for them is the home folder message under Changed.

### Added

- `diskcleaner run docker-images` deletes Docker images that no container uses,
  by running `docker image prune --all --force`; volumes, which hold data, are
  never touched. It runs only when `docker system df` reports space such images
  could free, and prints a `RUN` line with that size and Docker's own
  `Total reclaimed space` line; when they could free nothing, it prints only its
  `DOCKER` heading and exits with status 0. A removed image is pulled or built again the
  next time something needs it. If Docker Desktop is not running, it changes
  nothing and prints a `SKIPPED` line with exit status 0; if `docker` is not
  installed, it prints nothing and exits with status 0. A Docker that does not
  answer within `DISKCLEANER_DOCKER_TIMEOUT` seconds (default 30), or a prune
  that takes longer than `DISKCLEANER_DOCKER_PRUNE_TIMEOUT` seconds (default
  900), is stopped and reported as a failure with exit status 1. `--dry-run`
  prints a `WOULD RUN` line and counts the size Docker reports. With
  `--report FILE`, `count` is 1 when the prune succeeded and `kb` is how much
  the Docker Desktop data folder shrank. Right after a run that can be less
  than Docker reports, even 0, because Docker Desktop hands the space back to
  macOS gradually. `diskcleaner run docker-images` exits with status 2 and
  touches nothing when one of its two timeouts is not a whole number of seconds
  above zero or is more than 9223372036 seconds.
- `diskcleaner check STEP...`, for example
  `diskcleaner check go-cache docker-images`, takes one or more step names and
  changes nothing. It exits with status 0 when the timeouts of those steps are
  valid (only `docker-images` has any) and the home folder can be found;
  otherwise, and for a step name it does not know, it prints what is wrong, the
  same message `run` would, and exits with status 2. A script that runs several steps
  can call it first, so that a mistyped timeout stops it before anything is
  deleted. Other settings, such as the `DISKCLEANER_*_PROCESSES` patterns that
  tell which running programs make a step skip, are not checked ahead.

### Changed

- When the home folder cannot be determined, `diskcleaner run` now prints
  `STEP: no home directory:` and the reason, and exits with status 2, instead of
  reporting an unknown step.

## [0.4.0] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.4.0`; the
commands added in earlier versions work as in 0.3.1.

### Added

- `diskcleaner run go-cache` empties the two caches where Go keeps downloaded
  modules and compiled packages (the module cache and the build cache). It
  does so by running `go clean -modcache` and `go clean -cache`, each printed as
  a `RUN` line with the size of the folder it empties. The next Go build
  downloads and compiles them again, which makes it slower and needs a network
  connection. If `go build`, `go test` or another Go command that uses these
  caches is running when the command starts, it changes nothing and prints the
  reason as a `SKIPPED` line; a skip is not a failure and the exit status stays
  0. If `go` is not installed, the command prints nothing and exits with status
  0. `--dry-run` prints `WOULD RUN` lines instead and runs nothing. With
  `--report FILE`, `count` is the number of caches emptied (at most 2) and `kb`
  the space freed; if a `go clean` fails, its cache is not counted, only the
  space it did free is, and the failure makes the exit status 1.

## [0.3.1] - 2026-10-15

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.3.1`.

### Fixed

- `diskcleaner run swiftpm-cache` no longer deletes the Swift Package Manager
  cache while the Xcode app is open: 0.3.0 noticed only command-line builds, so
  a build started in Xcode could lose the packages it was reading. Now the
  command also skips while Xcode or its build service (`XCBBuildService`) is
  running, so quit Xcode before running it. The `SKIPPED` line now reads
  `a Swift package build, xcodebuild or Xcode is running`.
- `diskcleaner run swiftpm-cache` and `diskcleaner run xcode-derived-data` now
  recognise Xcode installed under another name, such as `Xcode-beta.app` or
  `Xcode_26.1.app`; 0.3.0 recognised only `Xcode.app`.

## [0.3.0] - 2026-10-14

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.3.0`; nothing
else changes for existing users.

### Added

- `diskcleaner run swiftpm-cache` deletes the Swift Package Manager cache
  (`~/Library/Caches/org.swift.swiftpm`), where Swift keeps downloaded copies of
  the packages your projects depend on. The next build downloads the packages it
  needs again, which makes it slower and needs a network connection. If a Swift
  package command (`swift build`, `swift package`, `swift test`, `swift run`) or
  `xcodebuild` is running when the command starts, it deletes nothing and prints
  the reason as a `SKIPPED` line; a skip is not a failure and the exit status
  stays 0. A build started while the command is deleting is not noticed, and
  neither is a build run from the Xcode app itself, so close Xcode first. If the
  cache folder is a symbolic link, only the link is deleted, not the folder it
  points to. `--dry-run` and `--report FILE` work as described under 0.1.0; in
  the report, `count` is 1 when the cache was deleted and 0 otherwise.

## [0.2.0] - 2026-10-14

Upgrade with `go install github.com/botforge-pro/diskcleaner@v0.2.0`; nothing
else changes for existing users.

### Added

- `diskcleaner run xcode-derived-data` deletes every folder in Xcode's
  DerivedData (`~/Library/Developer/Xcode/DerivedData`), where Xcode keeps the
  results of building and analysing projects. Files directly in that folder are
  kept. The next build in Xcode creates the folders again, which makes that build
  slower. If Xcode or a command-line `xcodebuild` is running when the command
  starts, it deletes nothing and prints the reason as a `SKIPPED` line; a skip is
  not a failure and the exit status stays 0. Quit Xcode first: a build started
  while the command is deleting is not noticed. If DerivedData is a symbolic
  link, the folders in the directory it points to are deleted and the link
  stays. `--dry-run` and `--report FILE` work as for `simulator-caches`;
  `count N` is the number of deleted folders.

## [0.1.0] - 2026-10-14

The first release of diskcleaner, a macOS command-line tool for freeing disk
space by removing files that development tools create and recreate on their own;
this release removes one kind of them. Install it with a Go toolchain:
`go install github.com/botforge-pro/diskcleaner@v0.1.0`.

### Added

- `diskcleaner run simulator-caches` frees space taken by iOS simulators in
  Xcode. When an app that uses machine-learning models (Apple's Core ML) runs in
  a simulator, the system compiles those models and keeps the compiled copies,
  which can grow to many gigabytes. The command deletes these compiled copies,
  one folder per app or service in each simulator, and nothing else. It is
  safe: the app compiles its models again on its next launch, which only makes
  that launch slower. A simulator that is running is
  left alone, and so are all simulators while Xcode is building or the Simulator
  app is open; each skip is printed with its reason.
- `diskcleaner run simulator-caches --dry-run` prints what would be deleted
  without deleting anything.
- `diskcleaner run simulator-caches --report FILE` also writes the totals to
  `FILE`, replacing its contents, as plain text lines: `count N` for the number
  of deleted folders, `kb N` for the space freed in units of 1024 bytes, and
  `failure` followed by the error message for each problem, such as a folder
  that could not be deleted or a simulator whose state could not be read. With
  `--dry-run` the totals are what would be deleted. Any failure makes the exit
  status 1.
- `diskcleaner version` prints the installed version.

[0.26.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.26.1
[0.26.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.26.0
[0.25.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.25.0
[0.24.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.24.0
[0.23.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.23.0
[0.22.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.22.1
[0.18.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.18.0
[0.17.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.17.1
[0.17.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.17.0
[0.16.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.16.0
[0.15.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.15.0
[0.14.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.14.1
[0.14.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.14.0
[0.13.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.13.1
[0.13.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.13.0
[0.12.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.12.0
[0.11.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.11.0
[0.10.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.10.0
[0.9.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.9.0
[0.8.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.8.0
[0.7.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.7.0
[0.6.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.6.0
[0.5.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.5.0
[0.4.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.4.0
[0.3.1]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.3.1
[0.3.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.3.0
[0.2.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.2.0
[0.1.0]: https://github.com/botforge-pro/diskcleaner/releases/tag/v0.1.0
