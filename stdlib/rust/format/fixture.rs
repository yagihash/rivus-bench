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
