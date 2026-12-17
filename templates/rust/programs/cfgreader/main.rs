// The entry of the config reader: load reads the files, read lexes and parses them, prepare renames, defaults and merges,
// and emit writes the result.
use crate::emit::{emit, emit_items, report};
use crate::fakes_conn::Conn;
use crate::fakes_fs::Fs;
use crate::parse_config::{Config, Val, ADDR};
use std::collections::BTreeMap;
use crate::parse_parser::{parse, ParseError};
use crate::xform_transform::{default, find_item, merge, overlay, rename, Item};

/// world is the file system of a run: a base config and an overlay, and what the sources put in them. A short base has no [net] section, and
/// a broken overlay ends with a character that no token starts with.
fn world(short: bool, broken: bool) -> Fs {
    {{probe}}
    let mut fs = Fs::new();
    let mut base = format!(
        "# {}\nver = {}\nname = {}\n",
        {{source "c-note"}}source_string_at("c-note"),
        {{source "c-ver"}}source_at("c-ver"),
        {{source "c-name"}}source_string_at("c-name"),
    );
    if !short {
        base += &format!("[net]\nhost = {}\nport = {}\n", {{source "c-host"}}source_string_at("c-host"), {{source "c-port"}}source_at("c-port"));
    }
    fs.write_file("base.cfg", &base);
    let tail = if broken { "$\n" } else { "" };
    let over = format!(
        "name = 7\n[net]\nmode = {}\nretry = {}\n{}",
        {{source "c-mode"}}source_string_at("c-mode"),
        {{source "c-retry"}}source_at("c-retry"),
        tail
    );
    fs.write_file("over.cfg", &over);
    fs
}

/// read parses the file of the path into c.
fn read(fs: &Fs, path: &str, c: &mut Config) -> Result<(), ParseError> {
    {{probe}}
    if !fs.open(path) {
        return Err(ParseError::Line(0));
    }
    {{layer "parse"}}parse(&fs.read_all(path), c)
}

/// prepare reads the base and the overlay, merges them and fills what is missing.
fn prepare(fs: &Fs, skip_over: bool) -> Result<Config, ParseError> {
    {{probe}}
    let mut base = Config::default();
    read(fs, "base.cfg", &mut base)?;
    rename(&mut base, "net.host", "net.addr");
    if !skip_over {
        let mut over = Config::default();
        {{layer "read"}}read(fs, "over.cfg", &mut over)?;
        {{layer "merge"}}merge(&mut base, over);
    }
    default(&mut base, "net.addr", Val::Text(String::from("local")));
    default(&mut base, "net.port", Val::Int(80));
    default(&mut base, "net.mode", Val::Text(String::from("plain")));
    default(&mut base, "net.retry", Val::Int(3));
    Ok(base)
}

/// run is the entry of a scenario: the answer is the config that was emitted, or the error that went to the log.
fn run(fs: &mut Fs, skip_over: bool) {
    {{probe}}
    let mut net = Conn::new();
    match prepare(fs, skip_over) {
        Ok(c) => {
            {{layer "emit"}}emit(fs, &mut net, &c);
            report(fs, &format!("ok {}", c[ADDR]));
        }
        Err(e) => report(fs, &format!("{}", e)),
    }
}

// cfg_main reads both files, cfg_base only a short base (the overlay is skipped, so the defaults fill the address, the port, the mode and the retries), and cfg_bad reads an
// overlay with a character that is no token.
pub fn cfg_main() {
    {{probe}}
    let mut fs = world(false, false);
    run(&mut fs, false);
}

pub fn cfg_base() {
    {{probe}}
    let mut fs = world(true, false);
    run(&mut fs, true);
}

pub fn cfg_bad() {
    {{probe}}
    let mut fs = world(false, true);
    run(&mut fs, false);
}

/// cfg_items puts two items into two tables, overlays one on the other and reads both back by key.
pub fn cfg_items() {
    {{probe}}
    let mut fs = Fs::new();
    let mut base: BTreeMap<String, Item> = BTreeMap::new();
    base.insert("a".to_string(), {{layer "iput"}}Item { val: {{source "c-ia"}}source_string_at("c-ia"), note: "n".to_string() });
    let mut top: BTreeMap<String, Item> = BTreeMap::new();
    top.insert("b".to_string(), Item { val: {{source "c-ib"}}source_string_at("c-ib"), note: "n".to_string() });
    let all = {{layer "imerge"}}overlay(&base, &top);
    let a = {{layer "ifa"}}find_item(&all, "a");
    let b = {{layer "ifb"}}find_item(&all, "b");
    {{layer "iemit"}}emit_items(&mut fs, &mut Conn::new(), &a, &b);
}
