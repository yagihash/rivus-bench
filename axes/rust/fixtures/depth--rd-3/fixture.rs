use crate::rt::{p, sink, sink_string, source, source_string};

// depth--rd-3: for each type a flow function and its control, which differs from it in one line.

struct FileInt {
    id: i64,
    other: i64,
}

struct FsInt {
    files: Vec<FileInt>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { id: v, other: 20 }] };
    sink(f.files[0].id.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { id: v, other: 20 }] };
    sink(f.files[0].other.clone());
}

struct FileString {
    id: String,
    other: String,
}

struct FsString {
    files: Vec<FileString>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { id: v, other: "c20".to_string() }] };
    sink_string(f.files[0].id.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { id: v, other: "c20".to_string() }] };
    sink_string(f.files[0].other.clone());
}
