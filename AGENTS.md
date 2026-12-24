# diskcleaner

Before the first action, open the development wiki through MCP and follow its reading procedure:
wikilayer://wikilayer.org/smee-again/codestyle
Read all common rules, scan the entire task outline, and read every section that could affect the work. Before the first edit, record what you read and why you skipped any top-level task branch.
Never rely on memory to save time. Before each new phase of work, open the wiki and reread each applicable section in full. If you're unsure whether a section applies, read it.

## Who it is for

Developers and the agents working for them: it removes what builds and
development tools leave behind and recreate on demand. Agents run it most, so
it never asks in the terminal, and `--help` and `config` tell everything needed
to use it.

## Configuration is tuning

- It works out of the box, on any developer's Mac, with no configuration: where
  a tool keeps its data is asked of the tool, not written in.
- Every setting has one entry that gives its config key, its flag and its help
  line: a step's own settings in its `builtin/<step>.yaml`, the settings of all
  steps in `internal/config`. The config file and the flags set the same keys.
- Each step runs from `builtin/NNN-<step>.yaml`, the digits being its place in
  a run: the names, paths, patterns and commands are in the file, and Go holds
  only the ways of applying them. The language of these files is
  `docs/step-language.md`. Its cases are in `builtin/NNN-<step>_test.yaml`,
  and the README's table of steps is made from these files by `make readme`.
- The config selects which steps run, where projects are and the thresholds.
- Every step runs unless turned off, a step that deletes what cannot come back
  included; such a step is marked as one in `--help` and in the README.

## Patterns of build tools

The groups in `builtin/processes.yaml` are checked against the real tools by
`make test-real-tools` (`TOOL=Gradle`, `TOOL=Swift` or `TOOL=Xcodebuild` to
narrow it), which runs Gradle,
its wrapper, `swift build`, `swift test` and `xcodebuild` on small projects for
a few minutes and needs `gradle` on `PATH` and the network. It is run by hand,
not in CI, on the owner's decision: run it after changing a group and when
Gradle, Swift or Xcode has a new major version. A failure prints the real
command line, ready for the step's test file.
