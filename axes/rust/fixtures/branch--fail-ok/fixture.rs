use crate::rt::{p, sink, sink_string, source, source_string};

// branch--fail-ok: for each type a flow function and its control, which differs from it in one line.

fn fetch_int(v: i64, ok: bool) -> Result<i64, String> {
    let _a = p("fixture.rs:5:4 fetch_int");
    if ok {
        return Ok(v);
    }
    Err(format!("bad: {}", v))
}

fn pass_int(v: i64, ok: bool) -> Result<i64, String> {
    let _a = p("fixture.rs:13:4 pass_int");
    let r = fetch_int(v, ok)?;
    Ok(r)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:19:15 flow_int");
    let v = source();
    let k = 20;
    let a = pass_int(v.clone(), false);
    let r1 = pass_int(k, true).unwrap();
    let r2 = pass_int(v, true).unwrap();
    sink(r2);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let v = source();
    let k = 20;
    let a = pass_int(v.clone(), false);
    let r1 = pass_int(k, true).unwrap();
    let r2 = pass_int(v, true).unwrap();
    sink(r1);
}

fn fetch_string(v: String, ok: bool) -> Result<String, String> {
    let _a = p("fixture.rs:39:4 fetch_string");
    if ok {
        return Ok(v);
    }
    Err(format!("bad: {}", v))
}

fn pass_string(v: String, ok: bool) -> Result<String, String> {
    let _a = p("fixture.rs:47:4 pass_string");
    let r = fetch_string(v, ok)?;
    Ok(r)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:53:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let a = pass_string(v.clone(), false);
    let r1 = pass_string(k, true).unwrap();
    let r2 = pass_string(v, true).unwrap();
    sink_string(r2);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:63:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let a = pass_string(v.clone(), false);
    let r1 = pass_string(k, true).unwrap();
    let r2 = pass_string(v, true).unwrap();
    sink_string(r1);
}
