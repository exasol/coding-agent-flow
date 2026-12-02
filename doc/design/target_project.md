# Target Project Design

## Filesystem Directory

`dsn~filesystem-directory~1`

`ResolveDirectory` in `internal/global/filesystem` resolves the symbolic links of the Target Project Path and returns the absolute path of the directory. Adapters pass this path to the tools. For an empty or missing path, an unreadable path, or a path to a file, it returns `E-CAF-13` with the path and the kind of problem.

Covers:

- `req~target-project-directory~1`
- `req~target-project-path-error~1`

Needs: impl, utest

Rationale: OpenFastTrace reads a missing path or a symbolic link as an empty project.

`internal/global` holds the domain classes, and `internal/global/filesystem` holds the file access. The architecture test allows `internal/global/filesystem` in adapters only.
