# Target Project Design

## Filesystem Directory

`dsn~filesystem-directory~1`

The package `internal/global/filesystem` gives the adapters of all domains the Target Project directory. `ResolveDirectory` resolves symbolic links in the Target Project Path, requires a directory, and returns its absolute path. The adapters pass this path to the tools.

Covers:

- `req~target-project-path~1`

Needs: impl, utest

Rationale: OpenFastTrace reads a missing path or a symbolic link as an empty project and reports valid tracing, so the adapters pass it the resolved directory.

`ResolveDirectory` returns `E-CAF-13` with the Target Project Path and the kind of problem:

| Target Project Path | Problem |
|---|---|
| empty | is empty |
| missing | is missing |
| unreadable, such as a path below a regular file | is unreadable |
| a regular file, or a symbolic link to one | is no directory |

`internal/global` holds domain classes and stays free of file access. The architecture test allows `internal/global/filesystem` in adapters only.
