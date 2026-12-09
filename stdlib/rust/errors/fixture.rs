use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_box_from() {
    let _a = p("fixture.rs:13:8 flow_box_from");
    let s = source_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_box_from() {
    let _a = p("fixture.rs:21:8 ctrl_1_box_from");
    let s = "c10".to_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_box_from_prefix() {
    let _a = p("fixture.rs:29:8 flow_box_from_prefix");
    let s = source_string();
    let g = s.get(..4);
    let p = g.unwrap_or("");
    let e: Box<dyn std::error::Error> = Box::from(p);
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_box_from_prefix() {
    let _a = p("fixture.rs:39:8 ctrl_1_box_from_prefix");
    let s = "c10".to_string();
    let g = s.get(..4);
    let p = g.unwrap_or("");
    let e: Box<dyn std::error::Error> = Box::from(p);
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_box_from_len() {
    let _a = p("fixture.rs:49:8 flow_box_from_len");
    let s = source_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let m = e.to_string();
    let n = m.len() as i64;
    sink(n);
}

pub fn ctrl_1_box_from_len() {
    let _a = p("fixture.rs:58:8 ctrl_1_box_from_len");
    let s = "c10".to_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let m = e.to_string();
    let n = m.len() as i64;
    sink(n);
}

pub fn flow_box_from_const_len() {
    let _a = p("fixture.rs:67:8 flow_box_from_const_len");
    let s = source_string();
    let _t = s;
    let e: Box<dyn std::error::Error> = Box::from("k");
    let m = e.to_string();
    let n = m.len() as i64;
    sink(n);
}

pub fn ctrl_1_box_from_const_len() {
    let _a = p("fixture.rs:77:8 ctrl_1_box_from_const_len");
    let s = "c10".to_string();
    let _t = s;
    let e: Box<dyn std::error::Error> = Box::from("k");
    let m = e.to_string();
    let n = m.len() as i64;
    sink(n);
}

pub fn flow_ioerror_new() {
    let _a = p("fixture.rs:87:8 flow_ioerror_new");
    let s = source_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_ioerror_new() {
    let _a = p("fixture.rs:95:8 ctrl_1_ioerror_new");
    let s = "c10".to_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_ioerror_into_inner() {
    let _a = p("fixture.rs:103:8 flow_ioerror_into_inner");
    let s = source_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let o = e.into_inner();
    let b = o.unwrap();
    let r = b.to_string();
    sink_string(r);
}

pub fn ctrl_1_ioerror_into_inner() {
    let _a = p("fixture.rs:113:8 ctrl_1_ioerror_into_inner");
    let s = "c10".to_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let o = e.into_inner();
    let b = o.unwrap();
    let r = b.to_string();
    sink_string(r);
}

pub fn flow_ioerror_kind() {
    let _a = p("fixture.rs:123:8 flow_ioerror_kind");
    let s = source_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let k = e.kind();
    let n = if k == std::io::ErrorKind::Other { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_ioerror_kind() {
    let _a = p("fixture.rs:132:8 ctrl_1_ioerror_kind");
    let s = "c10".to_string();
    let e = std::io::Error::new(std::io::ErrorKind::Other, s);
    let k = e.kind();
    let n = if k == std::io::ErrorKind::Other { 1 } else { 0 };
    sink(n);
}

pub fn flow_source_wrapped() {
    let _a = p("fixture.rs:141:8 flow_source_wrapped");
    let s = source_string();
    let inner = std::io::Error::new(std::io::ErrorKind::Other, s);
    let e = std::io::Error::new(std::io::ErrorKind::Other, inner);
    let o = std::error::Error::source(&e);
    let n = if o.is_some() { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_source_wrapped() {
    let _a = p("fixture.rs:151:8 ctrl_1_source_wrapped");
    let s = "c10".to_string();
    let inner = std::io::Error::new(std::io::ErrorKind::Other, s);
    let e = std::io::Error::new(std::io::ErrorKind::Other, inner);
    let o = std::error::Error::source(&e);
    let n = if o.is_some() { 1 } else { 0 };
    sink(n);
}

pub fn flow_parse_err() {
    let _a = p("fixture.rs:161:8 flow_parse_err");
    let s = source_string();
    let o = s.parse::<i64>();
    let e = o.unwrap_err();
    let r = e.to_string();
    sink_string(r);
}

pub fn ctrl_1_parse_err() {
    let _a = p("fixture.rs:170:8 ctrl_1_parse_err");
    let s = "c10".to_string();
    let o = s.parse::<i64>();
    let e = o.unwrap_err();
    let r = e.to_string();
    sink_string(r);
}

pub fn flow_downcast_ref() {
    let _a = p("fixture.rs:179:8 flow_downcast_ref");
    let s = source_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let o = e.downcast_ref::<std::num::ParseIntError>();
    let n = if o.is_some() { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_downcast_ref() {
    let _a = p("fixture.rs:188:8 ctrl_1_downcast_ref");
    let s = "c10".to_string();
    let e: Box<dyn std::error::Error> = Box::from(s);
    let o = e.downcast_ref::<std::num::ParseIntError>();
    let n = if o.is_some() { 1 } else { 0 };
    sink(n);
}
