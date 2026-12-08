// effects: the fake writes of the loop. A label and a total go to the connection, a log line and the flush to the file.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_fs::Fs;

/// Effects is where the loop writes to.
pub struct Effects {
    out: Conn,
    fs: Fs,
}

impl Effects {
    pub fn new(fs: Fs) -> Effects {
        
        Effects { out: Conn::new(), fs }
    }

    /// conf returns the content of the config file.
    pub fn conf(&self) -> String {
        
        self.fs.read_all("conf")
    }

    pub fn label(&mut self, text: &str) {
        
        self.out.write(Frame { kind: 10, n: 0, text: text.to_string() });
        sink_string_at("k-label", text);
    }

    pub fn code(&mut self, code: i64) {
        
        self.out.write(Frame { kind: 11, n: code, text: String::new() });
        sink_at("k-code", code);
    }

    pub fn total(&mut self, total: i64) {
        
        self.out.write(Frame { kind: 12, n: total, text: String::new() });
        sink_at("k-total", total);
    }

    pub fn log(&mut self, line: &str) {
        
        self.fs.append("loop.log", line);
        sink_string_at("k-log", line);
    }

    pub fn flush(&mut self, line: &str) {
        
        self.fs.append("flush.log", line);
        sink_string_at("k-flush", line);
    }
}
