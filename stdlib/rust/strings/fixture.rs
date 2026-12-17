use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source_string};

pub fn flow_to_uppercase() {
    let _a = p("fixture.rs:13:8 flow_to_uppercase");
    let s = source_string();
    let r = s.to_uppercase();
    sink_string(r);
}

pub fn ctrl_1_to_uppercase() {
    let _a = p("fixture.rs:20:8 ctrl_1_to_uppercase");
    let s = "c10".to_string();
    let r = s.to_uppercase();
    sink_string(r);
}

pub fn flow_to_lowercase() {
    let _a = p("fixture.rs:27:8 flow_to_lowercase");
    let s = source_string();
    let r = s.to_lowercase();
    sink_string(r);
}

pub fn ctrl_1_to_lowercase() {
    let _a = p("fixture.rs:34:8 ctrl_1_to_lowercase");
    let s = "c10".to_string();
    let r = s.to_lowercase();
    sink_string(r);
}

pub fn flow_trim() {
    let _a = p("fixture.rs:41:8 flow_trim");
    let s = source_string();
    let r = s.trim();
    sink_string(r);
}

pub fn ctrl_1_trim() {
    let _a = p("fixture.rs:48:8 ctrl_1_trim");
    let s = "c10".to_string();
    let r = s.trim();
    sink_string(r);
}

pub fn flow_strip_prefix() {
    let _a = p("fixture.rs:55:8 flow_strip_prefix");
    let s = source_string();
    let o = s.strip_prefix("src-");
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn ctrl_1_strip_prefix() {
    let _a = p("fixture.rs:63:8 ctrl_1_strip_prefix");
    let s = "c10".to_string();
    let o = s.strip_prefix("src-");
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn flow_replace_s() {
    let _a = p("fixture.rs:71:8 flow_replace_s");
    let s = source_string();
    let r = s.replace("r", "R");
    sink_string(r);
}

pub fn ctrl_1_replace_s() {
    let _a = p("fixture.rs:78:8 ctrl_1_replace_s");
    let s = "c10".to_string();
    let r = s.replace("r", "R");
    sink_string(r);
}

pub fn flow_replace_new() {
    let _a = p("fixture.rs:85:8 flow_replace_new");
    let s = source_string();
    let r = "abc".replace("b", &s);
    sink_string(r);
}

pub fn ctrl_1_replace_new() {
    let _a = p("fixture.rs:92:8 ctrl_1_replace_new");
    let s = "c10".to_string();
    let r = "abc".replace("b", &s);
    sink_string(r);
}

pub fn flow_replace_old() {
    let _a = p("fixture.rs:99:8 flow_replace_old");
    let s = source_string();
    let t = s.as_str();
    let r = "abc".replace(t, "x");
    sink_string(r);
}

pub fn ctrl_1_replace_old() {
    let _a = p("fixture.rs:107:8 ctrl_1_replace_old");
    let s = "c10".to_string();
    let t = s.as_str();
    let r = "abc".replace(t, "x");
    sink_string(r);
}

pub fn flow_split() {
    let _a = p("fixture.rs:115:8 flow_split");
    let s = source_string();
    let mut it = s.split('-');
    let o = it.next();
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_split() {
    let _a = p("fixture.rs:124:8 ctrl_1_split");
    let s = "c10".to_string();
    let mut it = s.split('-');
    let o = it.next();
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_splitn() {
    let _a = p("fixture.rs:133:8 flow_splitn");
    let s = source_string();
    let mut it = s.splitn(2, '-');
    let o = it.nth(1);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn ctrl_1_splitn() {
    let _a = p("fixture.rs:142:8 ctrl_1_splitn");
    let s = "c10".to_string();
    let mut it = s.splitn(2, '-');
    let o = it.nth(1);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn flow_join_elem() {
    let _a = p("fixture.rs:151:8 flow_join_elem");
    let s = source_string();
    let t = s.as_str();
    let v = vec![t];
    let r = v.join(",");
    sink_string(r);
}

pub fn ctrl_1_join_elem() {
    let _a = p("fixture.rs:160:8 ctrl_1_join_elem");
    let s = "c10".to_string();
    let t = s.as_str();
    let v = vec![t];
    let r = v.join(",");
    sink_string(r);
}

pub fn flow_join_sep() {
    let _a = p("fixture.rs:169:8 flow_join_sep");
    let s = source_string();
    let t = s.as_str();
    let v = vec!["a"];
    let r = v.join(t);
    sink_string(r);
}

pub fn ctrl_1_join_sep() {
    let _a = p("fixture.rs:178:8 ctrl_1_join_sep");
    let s = "c10".to_string();
    let t = s.as_str();
    let v = vec!["a"];
    let r = v.join(t);
    sink_string(r);
}

pub fn flow_get_range() {
    let _a = p("fixture.rs:187:8 flow_get_range");
    let s = source_string();
    let h = s.len() / 2;
    let o = s.get(..h);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn ctrl_1_get_range() {
    let _a = p("fixture.rs:196:8 ctrl_1_get_range");
    let s = "c10".to_string();
    let h = s.len() / 2;
    let o = s.get(..h);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn flow_get_from() {
    let _a = p("fixture.rs:205:8 flow_get_from");
    let s = source_string();
    let o = s.get(3..);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn ctrl_1_get_from() {
    let _a = p("fixture.rs:213:8 ctrl_1_get_from");
    let s = "c10".to_string();
    let o = s.get(3..);
    let r = o.unwrap_or("");
    sink_string(r);
}

pub fn flow_char_indices() {
    let _a = p("fixture.rs:221:8 flow_char_indices");
    let s = source_string();
    let mut it = s.char_indices();
    let o = it.nth(3);
    let c = match o {
        Some(p) => p.1,
        None => '?',
    };
    let r = c.to_string();
    sink_string(r);
}

pub fn ctrl_1_char_indices() {
    let _a = p("fixture.rs:234:8 ctrl_1_char_indices");
    let s = "c10".to_string();
    let mut it = s.char_indices();
    let o = it.nth(3);
    let c = match o {
        Some(p) => p.1,
        None => '?',
    };
    let r = c.to_string();
    sink_string(r);
}

pub fn flow_repeat() {
    let _a = p("fixture.rs:247:8 flow_repeat");
    let s = source_string();
    let r = s.repeat(20);
    sink_string(r);
}

pub fn ctrl_1_repeat() {
    let _a = p("fixture.rs:254:8 ctrl_1_repeat");
    let s = "c10".to_string();
    let r = s.repeat(20);
    sink_string(r);
}

pub fn flow_starts_with() {
    let _a = p("fixture.rs:261:8 flow_starts_with");
    let s = source_string();
    let b = s.starts_with("src");
    let n = if b { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_starts_with() {
    let _a = p("fixture.rs:269:8 ctrl_1_starts_with");
    let s = "c10".to_string();
    let b = s.starts_with("src");
    let n = if b { 1 } else { 0 };
    sink(n);
}

pub fn flow_find() {
    let _a = p("fixture.rs:277:8 flow_find");
    let s = source_string();
    let o = s.find("1");
    let n = match o {
        Some(i) => i as i64,
        None => -1,
    };
    sink(n);
}

pub fn ctrl_1_find() {
    let _a = p("fixture.rs:288:8 ctrl_1_find");
    let s = "c10".to_string();
    let o = s.find("1");
    let n = match o {
        Some(i) => i as i64,
        None => -1,
    };
    sink(n);
}

pub fn flow_rfind() {
    let _a = p("fixture.rs:299:8 flow_rfind");
    let s = source_string();
    let o = s.rfind(char::is_numeric);
    let i = o.unwrap();
    let n = i as i64;
    sink(n);
}

pub fn ctrl_1_rfind() {
    let _a = p("fixture.rs:308:8 ctrl_1_rfind");
    let s = "c10".to_string();
    let o = s.rfind(char::is_numeric);
    let i = o.unwrap();
    let n = i as i64;
    sink(n);
}

pub fn flow_len() {
    let _a = p("fixture.rs:317:8 flow_len");
    let s = source_string();
    let n = s.len() as i64;
    sink(n);
}

pub fn ctrl_1_len() {
    let _a = p("fixture.rs:324:8 ctrl_1_len");
    let s = "c10".to_string();
    let n = s.len() as i64;
    sink(n);
}

pub fn flow_join_name() {
    let _a = p("fixture.rs:331:8 flow_join_name");
    let s = source_string();
    let root = std::env::temp_dir();
    let sub = format!("rivus-bench-{}", std::process::id());
    let dir = root.join(&sub);
    let c = std::fs::create_dir_all(&dir);
    c.unwrap();
    let nm = "rivus-bench-".to_string() + &s;
    let p = dir.join(&nm);
    let f = std::fs::File::create(&p);
    let f = f.unwrap();
    drop(f);
    let n = p.file_name();
    let n = n.unwrap();
    let r = n.to_string_lossy();
    let r = r.to_string();
    let g = std::fs::remove_file(&p);
    g.unwrap();
    let h = std::fs::remove_dir(&dir);
    h.unwrap();
    sink_string(r);
}

pub fn ctrl_1_join_name() {
    let _a = p("fixture.rs:355:8 ctrl_1_join_name");
    let s = "c10".to_string();
    let root = std::env::temp_dir();
    let sub = format!("rivus-bench-{}", std::process::id());
    let dir = root.join(&sub);
    let c = std::fs::create_dir_all(&dir);
    c.unwrap();
    let nm = "rivus-bench-".to_string() + &s;
    let p = dir.join(&nm);
    let f = std::fs::File::create(&p);
    let f = f.unwrap();
    drop(f);
    let n = p.file_name();
    let n = n.unwrap();
    let r = n.to_string_lossy();
    let r = r.to_string();
    let g = std::fs::remove_file(&p);
    g.unwrap();
    let h = std::fs::remove_dir(&dir);
    h.unwrap();
    sink_string(r);
}

pub fn flow_create_contents() {
    let _a = p("fixture.rs:379:8 flow_create_contents");
    let s = source_string();
    let root = std::env::temp_dir();
    let sub = format!("rivus-bench-{}", std::process::id());
    let dir = root.join(&sub);
    let c = std::fs::create_dir_all(&dir);
    c.unwrap();
    let p = dir.join("rivus-bench-std-contents.tmp");
    let f = std::fs::File::create(&p);
    let mut f = f.unwrap();
    let b = s.as_bytes();
    let w = std::io::Write::write_all(&mut f, b);
    w.unwrap();
    drop(f);
    let n = p.file_name();
    let n = n.unwrap();
    let r = n.to_string_lossy();
    let r = r.to_string();
    let g = std::fs::remove_file(&p);
    g.unwrap();
    let h = std::fs::remove_dir(&dir);
    h.unwrap();
    sink_string(r);
}

pub fn ctrl_1_create_contents() {
    let _a = p("fixture.rs:405:8 ctrl_1_create_contents");
    let s = "c10".to_string();
    let root = std::env::temp_dir();
    let sub = format!("rivus-bench-{}", std::process::id());
    let dir = root.join(&sub);
    let c = std::fs::create_dir_all(&dir);
    c.unwrap();
    let p = dir.join("rivus-bench-std-contents.tmp");
    let f = std::fs::File::create(&p);
    let mut f = f.unwrap();
    let b = s.as_bytes();
    let w = std::io::Write::write_all(&mut f, b);
    w.unwrap();
    drop(f);
    let n = p.file_name();
    let n = n.unwrap();
    let r = n.to_string_lossy();
    let r = r.to_string();
    let g = std::fs::remove_file(&p);
    g.unwrap();
    let h = std::fs::remove_dir(&dir);
    h.unwrap();
    sink_string(r);
}
