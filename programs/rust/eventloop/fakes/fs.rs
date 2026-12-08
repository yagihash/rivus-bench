// The fake file system (docs/G15-PLAN.md §2): an ordered Vec of files with linear search. A missing path is a value, not a panic. No I/O, and no call of a source or a sink.

/// File is a path and its content.
pub struct File {
    pub path: String,
    pub content: String,
}

/// Fs is the fake file system.
pub struct Fs {
    files: Vec<File>,
}

impl Fs {
    pub fn new() -> Fs {
        {{probe}}
        Fs { files: Vec::new() }
    }

    fn find(&self, path: &str) -> Option<usize> {
        {{probe}}
        for (i, f) in self.files.iter().enumerate() {
            if f.path == path {
                return Some(i);
            }
        }
        None
    }

    /// open says whether the path exists.
    pub fn open(&self, path: &str) -> bool {
        {{probe}}
        self.find(path).is_some()
    }

    /// read_all returns the content of the path, and "" for a missing path.
    pub fn read_all(&self, path: &str) -> String {
        {{probe}}
        match self.find(path) {
            Some(i) => self.files[i].content.clone(),
            None => String::new(),
        }
    }

    /// write_file replaces the content of the path, and creates the file if it is missing.
    pub fn write_file(&mut self, path: &str, content: &str) {
        {{probe}}
        match self.find(path) {
            Some(i) => self.files[i].content = content.to_string(),
            None => self.files.push(File { path: path.to_string(), content: content.to_string() }),
        }
    }

    /// append adds a line (and a newline) to the content of the path.
    pub fn append(&mut self, path: &str, line: &str) {
        {{probe}}
        let text = self.read_all(path) + line + "\n";
        self.write_file(path, &text);
    }
}
