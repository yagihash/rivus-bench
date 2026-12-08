// emit: the config goes to a fake file, and its network keys to a fake connection; the Drop of a Guard writes the closing line of the log.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_fs::Fs;
use crate::parse_config::{Config, ADDR, MODE};
use crate::xform_transform::legacy;

/// Guard writes the closing line of the log when it goes out of scope.
struct Guard<'a> {
    fs: &'a mut Fs,
}

impl Drop for Guard<'_> {
    fn drop(&mut self) {
        {{probe}}
        self.fs.append("log", "done");
    }
}

/// text is the config as it is written to the file: every entry but the version.
fn text(c: &Config) -> String {
    {{probe}}
    let mut s = String::new();
    for e in &c.entries {
        if e.name == "ver" {
            continue;
        }
        s += &format!("{} = {}\n", e.name, e.val);
    }
    s
}

/// emit writes the file and sends the address, the port, the retries and the mode.
pub fn emit(fs: &mut Fs, net: &mut Conn, c: &Config) {
    {{probe}}
    let body = text(c);
    fs.write_file("out.cfg", &body);
    {{sink "k-file"}}sink_string_at("k-file", &body);
    let addr = format!("{}", c[ADDR]);
    net.write(Frame { kind: 1, n: c.int("net.port"), text: addr.clone() });
    {{sink "k-addr"}}sink_string_at("k-addr", &addr);
    {{sink "k-port"}}sink_at("k-port", c.int("net.port"));
    net.write(Frame { kind: 2, n: c.int("net.retry"), text: String::new() });
    {{sink "k-retry"}}sink_at("k-retry", c.int("net.retry"));
    let mode = if legacy(c) { String::from("compat") } else { format!("{}", c[MODE]) };
    net.write(Frame { kind: 3, n: 0, text: mode.clone() });
    {{sink "k-mode"}}sink_string_at("k-mode", &mode);
}

/// report appends the answer to the log: the error of a bad config, or its name.
pub fn report(fs: &mut Fs, line: &str) {
    {{probe}}
    let g = Guard { fs };
    g.fs.append("log", line);
    {{sink "k-log"}}sink_string_at("k-log", line);
}
