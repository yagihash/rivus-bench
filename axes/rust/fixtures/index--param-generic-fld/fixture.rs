use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-generic-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
}

fn first_gen_int<E>(es: &[E]) -> &E {
    let _a = p("fixture.rs:9:4 first_gen_int");
    &es[0]
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    sink(first_gen_int(&[ItmInt { a: source() }, ItmInt { a: 20 }]).a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    sink(first_gen_int(&[ItmInt { a: 20 }, ItmInt { a: source() }]).a.clone());
}

struct ItmString {
    a: String,
}

fn first_gen_string<E>(es: &[E]) -> &E {
    let _a = p("fixture.rs:28:4 first_gen_string");
    &es[0]
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    sink_string(first_gen_string(&[ItmString { a: source_string() }, ItmString { a: "c20".to_string() }]).a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    sink_string(first_gen_string(&[ItmString { a: "c20".to_string() }, ItmString { a: source_string() }]).a.clone());
}
