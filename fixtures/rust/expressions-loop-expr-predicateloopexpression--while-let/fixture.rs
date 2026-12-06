use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop ends when the pattern no longer matches: pop gives None.
    let mut v = vec![1, 2];
    while let Some(x) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_let_payload() {
    let _a = p("fixture.rs:21:8 flow_let_payload");
    let a: i64 = source();
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_skip() {
    let _a = p("fixture.rs:38:8 flow_let_skip");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_tag() {
    let _a = p("fixture.rs:55:8 flow_let_tag");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_payload_string() {
    let _a = p("fixture.rs:72:8 flow_let_payload_string");
    let a: String = source_string();
    let mut o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn flow_let_skip_string() {
    let _a = p("fixture.rs:89:8 flow_let_skip_string");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn flow_let_tag_string() {
    let _a = p("fixture.rs:106:8 flow_let_tag_string");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:123:8 ctrl_1");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:140:8 ctrl_2");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}
