use crate::rt::{p, sink, sink_string, source, source_string};

// depth--rd-4: for each type a flow function and its control, which differs from it in one line.

struct ContentInt {
    id: i64,
    other: i64,
}

struct FileInt {
    content: ContentInt,
}

struct FsInt {
    files: Vec<FileInt>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { content: ContentInt { id: v, other: 20 } }] };
    sink(f.files[0].content.id.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { content: ContentInt { id: v, other: 20 } }] };
    sink(f.files[0].content.other.clone());
}

struct ContentString {
    id: String,
    other: String,
}

struct FileString {
    content: ContentString,
}

struct FsString {
    files: Vec<FileString>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { content: ContentString { id: v, other: "c20".to_string() } }] };
    sink_string(f.files[0].content.id.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { content: ContentString { id: v, other: "c20".to_string() } }] };
    sink_string(f.files[0].content.other.clone());
}
