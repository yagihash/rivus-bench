use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_format_arg() {
    let _a = p("fixture.rs:13:8 flow_format_arg");
    let s = source_string();
    let r = format!("{}", s);
    sink_string(r);
}

pub fn ctrl_1_format_arg() {
    let _a = p("fixture.rs:20:8 ctrl_1_format_arg");
    let s = "c10".to_string();
    let r = format!("{}", s);
    sink_string(r);
}

pub fn flow_format_const() {
    let _a = p("fixture.rs:27:8 flow_format_const");
    let s = source_string();
    let _t = s.len();
    let r = format!("{}-{}", "k", 1);
    sink_string(r);
}

pub fn ctrl_1_format_const() {
    let _a = p("fixture.rs:35:8 ctrl_1_format_const");
    let s = "c10".to_string();
    let _t = s.len();
    let r = format!("{}-{}", "k", 1);
    sink_string(r);
}

pub fn flow_format_debug() {
    let _a = p("fixture.rs:43:8 flow_format_debug");
    let s = source_string();
    let r = format!("{:?}", s);
    sink_string(r);
}

pub fn ctrl_1_format_debug() {
    let _a = p("fixture.rs:50:8 ctrl_1_format_debug");
    let s = "c10".to_string();
    let r = format!("{:?}", s);
    sink_string(r);
}

pub fn flow_format_hex() {
    let _a = p("fixture.rs:57:8 flow_format_hex");
    let s = source_string();
    let b = s.as_bytes();
    let r = format!("{:x?}", b);
    sink_string(r);
}

pub fn ctrl_1_format_hex() {
    let _a = p("fixture.rs:65:8 ctrl_1_format_hex");
    let s = "c10".to_string();
    let b = s.as_bytes();
    let r = format!("{:x?}", b);
    sink_string(r);
}

pub fn flow_format_prec() {
    let _a = p("fixture.rs:73:8 flow_format_prec");
    let s = source_string();
    let r = format!("{:.4}", s);
    sink_string(r);
}

pub fn ctrl_1_format_prec() {
    let _a = p("fixture.rs:80:8 ctrl_1_format_prec");
    let s = "c10".to_string();
    let r = format!("{:.4}", s);
    sink_string(r);
}

pub fn flow_format_len() {
    let _a = p("fixture.rs:87:8 flow_format_len");
    let s = source_string();
    let r = format!("{}", s);
    let n = r.len() as i64;
    sink(n);
}

pub fn ctrl_1_format_len() {
    let _a = p("fixture.rs:95:8 ctrl_1_format_len");
    let s = "c10".to_string();
    let r = format!("{}", s);
    let n = r.len() as i64;
    sink(n);
}

pub fn flow_format_type() {
    let _a = p("fixture.rs:103:8 flow_format_type");
    let s = source_string();
    let r = format!("{}", std::any::type_name_of_val(&s));
    let n = r.len() as i64;
    sink(n);
}

pub fn ctrl_1_format_type() {
    let _a = p("fixture.rs:111:8 ctrl_1_format_type");
    let s = "c10".to_string();
    let r = format!("{}", std::any::type_name_of_val(&s));
    let n = r.len() as i64;
    sink(n);
}

pub fn flow_write_s() {
    let _a = p("fixture.rs:119:8 flow_write_s");
    use std::fmt::Write;
    let s = source_string();
    let mut b = String::new();
    write!(b, "{}", s).unwrap();
    sink_string(b);
}

pub fn ctrl_1_write_s() {
    let _a = p("fixture.rs:128:8 ctrl_1_write_s");
    use std::fmt::Write;
    let s = "c10".to_string();
    let mut b = String::new();
    write!(b, "{}", s).unwrap();
    sink_string(b);
}

pub fn flow_write_other() {
    let _a = p("fixture.rs:137:8 flow_write_other");
    use std::fmt::Write;
    let s = source_string();
    let mut b = String::new();
    let c = String::new();
    write!(b, "{}", s).unwrap();
    sink_string(c);
}

pub fn ctrl_1_write_other() {
    let _a = p("fixture.rs:147:8 ctrl_1_write_other");
    use std::fmt::Write;
    let s = "c10".to_string();
    let mut b = String::new();
    let c = String::new();
    write!(b, "{}", s).unwrap();
    sink_string(c);
}

pub fn flow_push_str() {
    let _a = p("fixture.rs:157:8 flow_push_str");
    let s = source_string();
    let mut b = String::new();
    b.push_str(&s);
    sink_string(b);
}

pub fn ctrl_1_push_str() {
    let _a = p("fixture.rs:165:8 ctrl_1_push_str");
    let s = "c10".to_string();
    let mut b = String::new();
    b.push_str(&s);
    sink_string(b);
}

pub fn flow_push_str_other() {
    let _a = p("fixture.rs:173:8 flow_push_str_other");
    let s = source_string();
    let mut b = String::new();
    let c = String::new();
    b.push_str(&s);
    sink_string(c);
}

pub fn ctrl_1_push_str_other() {
    let _a = p("fixture.rs:182:8 ctrl_1_push_str_other");
    let s = "c10".to_string();
    let mut b = String::new();
    let c = String::new();
    b.push_str(&s);
    sink_string(c);
}

pub fn flow_to_string() {
    let _a = p("fixture.rs:191:8 flow_to_string");
    let s = source_string();
    let r = s.to_string();
    sink_string(r);
}

pub fn ctrl_1_to_string() {
    let _a = p("fixture.rs:198:8 ctrl_1_to_string");
    let s = "c10".to_string();
    let r = s.to_string();
    sink_string(r);
}

pub fn flow_int_to_string() {
    let _a = p("fixture.rs:205:8 flow_int_to_string");
    let n = source();
    let r = n.to_string();
    sink_string(r);
}

pub fn ctrl_1_int_to_string() {
    let _a = p("fixture.rs:212:8 ctrl_1_int_to_string");
    let n = 10;
    let r = n.to_string();
    sink_string(r);
}

pub fn flow_bufwriter_write_all() {
    let _a = p("fixture.rs:219:8 flow_bufwriter_write_all");
    let s = source_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut w, b);
    o.unwrap();
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn ctrl_1_bufwriter_write_all() {
    let _a = p("fixture.rs:234:8 ctrl_1_bufwriter_write_all");
    let s = "c10".to_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut w, b);
    o.unwrap();
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn flow_bufwriter_flush() {
    let _a = p("fixture.rs:249:8 flow_bufwriter_flush");
    let s = source_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut w, b);
    o.unwrap();
    let f = std::io::Write::flush(&mut w);
    f.unwrap();
    let g = w.get_ref();
    let v = g.clone();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn ctrl_1_bufwriter_flush() {
    let _a = p("fixture.rs:266:8 ctrl_1_bufwriter_flush");
    let s = "c10".to_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut w, b);
    o.unwrap();
    let f = std::io::Write::flush(&mut w);
    f.unwrap();
    let g = w.get_ref();
    let v = g.clone();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn flow_bufwriter_other() {
    let _a = p("fixture.rs:283:8 flow_bufwriter_other");
    let s = source_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let inner2: Vec<u8> = Vec::new();
    let mut spare = std::io::BufWriter::new(inner2);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut spare, b);
    o.unwrap();
    let o3 = std::io::Write::write_all(&mut w, b"k");
    o3.unwrap();
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn ctrl_1_bufwriter_other() {
    let _a = p("fixture.rs:302:8 ctrl_1_bufwriter_other");
    let s = "c10".to_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    let inner2: Vec<u8> = Vec::new();
    let mut spare = std::io::BufWriter::new(inner2);
    let b = s.as_bytes();
    let o = std::io::Write::write_all(&mut spare, b);
    o.unwrap();
    let o3 = std::io::Write::write_all(&mut w, b"k");
    o3.unwrap();
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

fn put_buffered(w: &mut std::io::BufWriter<Vec<u8>>, v: &str) {
    let _a = p("fixture.rs:321:4 put_buffered");
    let b = v.as_bytes();
    let o = std::io::Write::write_all(w, b);
    o.unwrap();
}

pub fn flow_bufwriter_arg() {
    let _a = p("fixture.rs:328:8 flow_bufwriter_arg");
    let s = source_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    put_buffered(&mut w, &s);
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}

pub fn ctrl_1_bufwriter_arg() {
    let _a = p("fixture.rs:341:8 ctrl_1_bufwriter_arg");
    let s = "c10".to_string();
    let inner: Vec<u8> = Vec::new();
    let mut w = std::io::BufWriter::new(inner);
    put_buffered(&mut w, &s);
    let i = w.into_inner();
    let v = i.unwrap();
    let o2 = String::from_utf8(v);
    let r = o2.unwrap();
    sink_string(r);
}
