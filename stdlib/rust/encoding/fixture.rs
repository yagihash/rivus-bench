use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source_string};

pub fn flow_hex_s() {
    let _a = p("fixture.rs:13:8 flow_hex_s");
    let s = source_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in b {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    sink_string(r);
}

pub fn ctrl_1_hex_s() {
    let _a = p("fixture.rs:25:8 ctrl_1_hex_s");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in b {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    sink_string(r);
}

pub fn flow_hex_len() {
    let _a = p("fixture.rs:37:8 flow_hex_len");
    let s = source_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in b {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    let n = r.len() as i64;
    sink(n);
}

pub fn ctrl_1_hex_len() {
    let _a = p("fixture.rs:50:8 ctrl_1_hex_len");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in b {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    let n = r.len() as i64;
    sink(n);
}

pub fn flow_hex_prefix_len() {
    let _a = p("fixture.rs:63:8 flow_hex_prefix_len");
    let s = source_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in &b[..3] {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    let n = r.len() as i64;
    sink(n);
}

pub fn ctrl_1_hex_prefix_len() {
    let _a = p("fixture.rs:76:8 ctrl_1_hex_prefix_len");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let mut r = String::new();
    for c in &b[..3] {
    let h = format!("{:02x}", c);
    r.push_str(&h);
    }
    let n = r.len() as i64;
    sink(n);
}

pub fn flow_radix_digits() {
    let _a = p("fixture.rs:89:8 flow_radix_digits");
    let s = source_string();
    let d = &s[3..];
    let o = i64::from_str_radix(d, 10);
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn ctrl_1_radix_digits() {
    let _a = p("fixture.rs:98:8 ctrl_1_radix_digits");
    let s = "c10".to_string();
    let d = &s[3..];
    let o = i64::from_str_radix(d, 10);
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn flow_radix_s() {
    let _a = p("fixture.rs:107:8 flow_radix_s");
    let s = source_string();
    let o = i64::from_str_radix(&s, 10);
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn ctrl_1_radix_s() {
    let _a = p("fixture.rs:115:8 ctrl_1_radix_s");
    let s = "c10".to_string();
    let o = i64::from_str_radix(&s, 10);
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn flow_from_utf8() {
    let _a = p("fixture.rs:123:8 flow_from_utf8");
    let s = source_string();
    let b = s.into_bytes();
    let o = String::from_utf8(b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_from_utf8() {
    let _a = p("fixture.rs:132:8 ctrl_1_from_utf8");
    let s = "c10".to_string();
    let b = s.into_bytes();
    let o = String::from_utf8(b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_from_utf8_prefix() {
    let _a = p("fixture.rs:141:8 flow_from_utf8_prefix");
    let s = source_string();
    let b = s.as_bytes();
    let i = b.iter();
    let it = i.take(4);
    let c = it.copied();
    let v: Vec<u8> = c.collect();
    let o = String::from_utf8(v);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_from_utf8_prefix() {
    let _a = p("fixture.rs:154:8 ctrl_1_from_utf8_prefix");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let i = b.iter();
    let it = i.take(4);
    let c = it.copied();
    let v: Vec<u8> = c.collect();
    let o = String::from_utf8(v);
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_from_utf8_lossy() {
    let _a = p("fixture.rs:167:8 flow_from_utf8_lossy");
    let s = source_string();
    let b = s.as_bytes();
    let c = String::from_utf8_lossy(b);
    let r = c.into_owned();
    sink_string(r);
}

pub fn ctrl_1_from_utf8_lossy() {
    let _a = p("fixture.rs:176:8 ctrl_1_from_utf8_lossy");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let c = String::from_utf8_lossy(b);
    let r = c.into_owned();
    sink_string(r);
}

pub fn flow_parse_digits() {
    let _a = p("fixture.rs:185:8 flow_parse_digits");
    let s = source_string();
    let d = &s[3..];
    let o = d.parse::<i64>();
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn ctrl_1_parse_digits() {
    let _a = p("fixture.rs:194:8 ctrl_1_parse_digits");
    let s = "c10".to_string();
    let d = &s[3..];
    let o = d.parse::<i64>();
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn flow_parse_s() {
    let _a = p("fixture.rs:203:8 flow_parse_s");
    let s = source_string();
    let o = s.parse::<i64>();
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn ctrl_1_parse_s() {
    let _a = p("fixture.rs:211:8 ctrl_1_parse_s");
    let s = "c10".to_string();
    let o = s.parse::<i64>();
    let n = o.unwrap_or(0);
    sink(n);
}

pub fn flow_escape_default() {
    let _a = p("fixture.rs:219:8 flow_escape_default");
    let s = source_string();
    let e = s.escape_default();
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_escape_default() {
    let _a = p("fixture.rs:227:8 ctrl_1_escape_default");
    let s = "c10".to_string();
    let e = s.escape_default();
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_escape_debug() {
    let _a = p("fixture.rs:235:8 flow_escape_debug");
    let s = source_string();
    let e = s.escape_debug();
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_escape_debug() {
    let _a = p("fixture.rs:243:8 ctrl_1_escape_debug");
    let s = "c10".to_string();
    let e = s.escape_debug();
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_from_utf8_outside_b() {
    let _a = p("fixture.rs:251:8 flow_from_utf8_outside_b");
    let s = source_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let o = String::from_utf8(b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_from_utf8_outside_b() {
    let _a = p("fixture.rs:266:8 ctrl_1_from_utf8_outside_b");
    let s = "c10".to_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let o = String::from_utf8(b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_from_utf8_outside_other() {
    let _a = p("fixture.rs:281:8 flow_from_utf8_outside_other");
    let s = source_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let p = &b[..8];
    let v = p.to_vec();
    let o = String::from_utf8(v);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_from_utf8_outside_other() {
    let _a = p("fixture.rs:298:8 ctrl_1_from_utf8_outside_other");
    let s = "c10".to_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let p = &b[..8];
    let v = p.to_vec();
    let o = String::from_utf8(v);
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_str_from_utf8_outside_a() {
    let _a = p("fixture.rs:315:8 flow_str_from_utf8_outside_a");
    let s = source_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\",\"b\":\"k\"}";
    b.extend_from_slice(t);
    let o = std::str::from_utf8(&b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_str_from_utf8_outside_a() {
    let _a = p("fixture.rs:330:8 ctrl_1_str_from_utf8_outside_a");
    let s = "c10".to_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\",\"b\":\"k\"}";
    b.extend_from_slice(t);
    let o = std::str::from_utf8(&b);
    let r = o.unwrap();
    sink_string(r);
}

pub fn flow_str_from_utf8_outside_other() {
    let _a = p("fixture.rs:345:8 flow_str_from_utf8_outside_other");
    let s = source_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let p = &b[..8];
    let o = std::str::from_utf8(p);
    let r = o.unwrap();
    sink_string(r);
}

pub fn ctrl_1_str_from_utf8_outside_other() {
    let _a = p("fixture.rs:361:8 ctrl_1_str_from_utf8_outside_other");
    let s = "c10".to_string();
    let mut b = Vec::new();
    let h = b"{\"a\":\"k\",\"b\":\"";
    b.extend_from_slice(h);
    let sb = s.as_bytes();
    b.extend_from_slice(sb);
    let t = b"\"}";
    b.extend_from_slice(t);
    let p = &b[..8];
    let o = std::str::from_utf8(p);
    let r = o.unwrap();
    sink_string(r);
}
