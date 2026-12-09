package domain

// StartDirectory is the directory where the CAF Caller starts CAF. The Target Project Finder searches from there for the
// Target Project.
type StartDirectory struct {
	path string
}

func NewStartDirectory(path string) StartDirectory {
	return StartDirectory{path: path}
}

func (directory StartDirectory) Path() string {
	return directory.path
}
