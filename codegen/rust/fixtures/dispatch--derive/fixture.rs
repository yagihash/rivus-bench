use crate::rt::{p, sink, sink_string, source, source_string};

use pm::*;

// dispatch--derive: for each unit a flow function and its control, which differs from it in one line.

#[derive(Dispatch)] struct CellInt {
    alpha: i64,
    beta: i64,
}

impl CellInt {
    fn alpha_of(&self) -> i64 {
        let _a = p("fixture.rs:13:8 alpha_of");
        self.alpha.clone()
    }

    fn beta_of(&self) -> i64 {
        let _a = p("fixture.rs:18:8 beta_of");
        self.beta.clone()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(c.get("alpha"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:30:15 ctrl_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(c.get("beta"));
}

#[derive(Dispatch)] struct CellString {
    alpha: String,
    beta: String,
}

impl CellString {
    fn alpha_of(&self) -> String {
        let _a = p("fixture.rs:42:8 alpha_of");
        self.alpha.clone()
    }

    fn beta_of(&self) -> String {
        let _a = p("fixture.rs:47:8 beta_of");
        self.beta.clone()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:53:15 flow_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(c.get("alpha"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:59:15 ctrl_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(c.get("beta"));
}
