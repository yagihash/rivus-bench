// effects: the fake writes of the program: the snapshot, the audit file and the error log of the primary index, and the one snapshot file of
// the mirror.
use crate::fakes_fs::Fs;
use crate::index::Out;

/// Effects are the fake writes of the primary index: the snapshot, the audit file and the error log.
pub struct Effects {
    fs: Fs,
}

impl Effects {
    pub fn new() -> Effects {
        {{probe}}
        Effects { fs: Fs::new() }
    }
}

impl Out for Effects {
    fn terms(&mut self, line: &str) {
        {{probe}}
        self.fs.append("snapshot", line);
        {{sink "k-terms"}}sink_string_at("k-terms", line);
    }

    fn tags(&mut self, line: &str) {
        {{probe}}
        self.fs.append("snapshot", line);
        {{sink "k-tags"}}sink_string_at("k-tags", line);
    }

    fn names(&mut self, line: &str) {
        {{probe}}
        self.fs.append("snapshot", line);
        {{sink "k-names"}}sink_string_at("k-names", line);
    }

    fn docs(&mut self, line: &str) {
        {{probe}}
        self.fs.append("snapshot", line);
        {{sink "k-docs"}}sink_string_at("k-docs", line);
    }

    fn audit(&mut self, line: &str) {
        {{probe}}
        self.fs.append("audit", line);
        {{sink "k-audit"}}sink_string_at("k-audit", line);
    }

    fn err(&mut self, text: &str) {
        {{probe}}
        self.fs.append("errors", text);
        {{sink "k-err"}}sink_string_at("k-err", text);
    }
}

/// Mirror is the replica's out: one snapshot file for every section, and nothing else (the audit and the error text are the no-ops of
/// the trait).
pub struct Mirror {
    fs: Fs,
}

impl Mirror {
    pub fn new() -> Mirror {
        {{probe}}
        Mirror { fs: Fs::new() }
    }

    fn write(&mut self, line: &str) {
        {{probe}}
        self.fs.append("mirror", line);
        {{sink "k-mirror"}}sink_string_at("k-mirror", line);
    }
}

impl Out for Mirror {
    fn terms(&mut self, line: &str) {
        {{probe}}
        self.write(line);
    }

    fn tags(&mut self, line: &str) {
        {{probe}}
        self.write(line);
    }

    fn names(&mut self, line: &str) {
        {{probe}}
        self.write(line);
    }

    fn docs(&mut self, line: &str) {
        {{probe}}
        self.write(line);
    }
}
