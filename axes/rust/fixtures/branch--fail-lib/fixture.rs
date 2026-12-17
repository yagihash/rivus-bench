use crate::rt::{p, sink, sink_string, source, source_string};

// branch--fail-lib: for each type a flow function and its control, which differs from it in one line.

fn fetch_int(v: i64, ok: bool) -> Result<i64, std::io::Error> {
    let _a = p("fixture.rs:5:4 fetch_int");
    if ok {
        return Ok(30);
    }
    Err(std::io::Error::new(std::io::ErrorKind::Other, format!("bad: {}", v)))
}

fn pass_int(v: i64, ok: bool) -> Result<i64, std::io::Error> {
    let _a = p("fixture.rs:13:4 pass_int");
    let r = fetch_int(v, ok)?;
    Ok(r)
}

fn dec_int(e: std::io::Error) -> i64 {
    let _a = p("fixture.rs:19:4 dec_int");
    e.to_string().strip_prefix("bad: ").unwrap().parse::<i64>().unwrap()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let v = source();
    let a = pass_int(v.clone(), false);
    let r = pass_int(v, true);
    sink(dec_int(a.unwrap_err()));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let v = source();
    let a = pass_int(v.clone(), false);
    let r = pass_int(v, true);
    sink(r.unwrap());
}

fn fetch_string(v: String, ok: bool) -> Result<String, std::io::Error> {
    let _a = p("fixture.rs:40:4 fetch_string");
    if ok {
        return Ok("c30".to_string());
    }
    Err(std::io::Error::new(std::io::ErrorKind::Other, format!("bad: {}", v)))
}

fn pass_string(v: String, ok: bool) -> Result<String, std::io::Error> {
    let _a = p("fixture.rs:48:4 pass_string");
    let r = fetch_string(v, ok)?;
    Ok(r)
}

fn dec_string(e: std::io::Error) -> String {
    let _a = p("fixture.rs:54:4 dec_string");
    e.to_string().strip_prefix("bad: ").unwrap().parse::<String>().unwrap()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let v = source_string();
    let a = pass_string(v.clone(), false);
    let r = pass_string(v, true);
    sink_string(dec_string(a.unwrap_err()));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    let v = source_string();
    let a = pass_string(v.clone(), false);
    let r = pass_string(v, true);
    sink_string(r.unwrap());
}
