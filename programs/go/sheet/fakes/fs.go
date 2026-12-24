package fakes

// File is a path and its content.
type File struct {
	Path    string
	Content string
}

// FS is a fake file system: an ordered slice of files. A missing path is a value, not a panic.
type FS struct {
	files []File
}

func (s *FS) find(path string) int {
	for i, f := range s.files {
		if f.Path == path {
			return i
		}
	}
	return -1
}

// Open says whether the path exists.
func (s *FS) Open(path string) bool {
	return s.find(path) >= 0
}

// ReadAll returns the content of the path, and "" for a missing path.
func (s *FS) ReadAll(path string) string {
	if i := s.find(path); i >= 0 {
		return s.files[i].Content
	}
	return ""
}

// WriteFile replaces the content of the path, and creates the file if it is missing.
func (s *FS) WriteFile(path, content string) {
	if i := s.find(path); i >= 0 {
		s.files[i].Content = content
		return
	}
	s.files = append(s.files, File{path, content})
}

// Append adds a line (and a newline) to the content of the path.
func (s *FS) Append(path, line string) {
	s.WriteFile(path, s.ReadAll(path)+line+"\n")
}
