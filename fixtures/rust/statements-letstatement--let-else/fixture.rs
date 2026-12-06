use crate::rt::{d, p, t};

fn pick(ok: bool) -> Option<i32> {
    let _a = p("fixture.rs:3:4 pick");
    if ok { Some(5) } else { None }
}

pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    // The pattern is refutable: when it does not match, the `else` block runs and has to diverge.
    let r = pick(d());
    let Some(x) = r else {
        t(2);
        return;
    };
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_else_matched() {
    let _a = p("fixture.rs:25:8 flow_else_matched");
    let a: i64 = source();
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_kept() {
    let _a = p("fixture.rs:42:8 flow_else_kept");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_diverge() {
    let _a = p("fixture.rs:59:8 flow_else_diverge");
    let a: i64 = 10;
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_matched_string() {
    let _a = p("fixture.rs:76:8 flow_else_matched_string");
    let a: String = source_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_kept_string() {
    let _a = p("fixture.rs:93:8 flow_else_kept_string");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn flow_else_diverge_string() {
    let _a = p("fixture.rs:110:8 flow_else_diverge_string");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:127:8 ctrl_1");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:144:8 ctrl_2");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink_string(x);
}
