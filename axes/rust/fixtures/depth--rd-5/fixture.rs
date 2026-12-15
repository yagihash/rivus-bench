use crate::rt::{p, sink, sink_string, source, source_string};

// depth--rd-5: for each type a flow function and its control, which differs from it in one line.

struct ContentInt {
    ids: Vec<i64>,
}

struct FileInt {
    content: ContentInt,
}

struct FsInt {
    files: Vec<FileInt>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { content: ContentInt { ids: vec![v, 20] } }] };
    sink(f.files[0].content.ids[0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let v = source();
    let f = FsInt { files: vec![FileInt { content: ContentInt { ids: vec![v, 20] } }] };
    sink(f.files[0].content.ids[1].clone());
}

struct ContentString {
    ids: Vec<String>,
}

struct FileString {
    content: ContentString,
}

struct FsString {
    files: Vec<FileString>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { content: ContentString { ids: vec![v, "c20".to_string()] } }] };
    sink_string(f.files[0].content.ids[0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:50:15 ctrl_string");
    let v = source_string();
    let f = FsString { files: vec![FileString { content: ContentString { ids: vec![v, "c20".to_string()] } }] };
    sink_string(f.files[0].content.ids[1].clone());
}
