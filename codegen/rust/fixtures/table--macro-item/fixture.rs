use crate::rt::{p, sink, sink_string, source, source_string};

// table--macro-item: for each unit a flow function and its control, which differs from it in one line.

enum FieldInt {
    V,
    W,
}

macro_rules! def_names_int {
    ($f:ident, $($n:literal),*) => {
        fn $f() -> &'static [&'static str] {
            let _a = p("fixture.rs:12:9 names_int");
            &[$($n),*]
        }
    };
}

def_names_int!(names_int, "v", "w");

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:21:15 flow_int");
    let a = source();
    let b = 20;
    let mut m = std::collections::BTreeMap::<&str, i64>::new();
    m.insert(names_int()[FieldInt::V as usize], a);
    m.insert(names_int()[FieldInt::W as usize], b);
    sink(m["v"].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let a = source();
    let b = 20;
    let mut m = std::collections::BTreeMap::<&str, i64>::new();
    m.insert(names_int()[FieldInt::V as usize], a);
    m.insert(names_int()[FieldInt::W as usize], b);
    sink(m["w"].clone());
}

enum FieldString {
    V,
    W,
}

macro_rules! def_names_string {
    ($f:ident, $($n:literal),*) => {
        fn $f() -> &'static [&'static str] {
            let _a = p("fixture.rs:48:9 names_string");
            &[$($n),*]
        }
    };
}

def_names_string!(names_string, "v", "w");

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let mut m = std::collections::BTreeMap::<&str, String>::new();
    m.insert(names_string()[FieldString::V as usize], a);
    m.insert(names_string()[FieldString::W as usize], b);
    sink_string(m["v"].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let mut m = std::collections::BTreeMap::<&str, String>::new();
    m.insert(names_string()[FieldString::V as usize], a);
    m.insert(names_string()[FieldString::W as usize], b);
    sink_string(m["w"].clone());
}
