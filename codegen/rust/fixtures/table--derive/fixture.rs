use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// table--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(NamesInt)]
enum FieldInt {
    V,
    W,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    let a = source();
    let b = 20;
    let mut m = std::collections::BTreeMap::<&str, i64>::new();
    m.insert(FieldInt::names()[FieldInt::V as usize], a);
    m.insert(FieldInt::names()[FieldInt::W as usize], b);
    sink(m["v"].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let a = source();
    let b = 20;
    let mut m = std::collections::BTreeMap::<&str, i64>::new();
    m.insert(FieldInt::names()[FieldInt::V as usize], a);
    m.insert(FieldInt::names()[FieldInt::W as usize], b);
    sink(m["w"].clone());
}

#[derive(NamesString)]
enum FieldString {
    V,
    W,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let mut m = std::collections::BTreeMap::<&str, String>::new();
    m.insert(FieldString::names()[FieldString::V as usize], a);
    m.insert(FieldString::names()[FieldString::W as usize], b);
    sink_string(m["v"].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let mut m = std::collections::BTreeMap::<&str, String>::new();
    m.insert(FieldString::names()[FieldString::V as usize], a);
    m.insert(FieldString::names()[FieldString::W as usize], b);
    sink_string(m["w"].clone());
}
