use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(1);
    }
    if let Some(x) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_let_payload() {
    let _a = p("fixture.rs:22:8 flow_let_payload");
    let a: i64 = source();
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_kept() {
    let _a = p("fixture.rs:38:8 flow_let_kept");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_tag() {
    let _a = p("fixture.rs:54:8 flow_let_tag");
    let a: i64 = 10;
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_payload_string() {
    let _a = p("fixture.rs:70:8 flow_let_payload_string");
    let a: String = source_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if let Some(v) = o {
        x = v;
    }
    sink_string(x);
}

pub fn flow_let_kept_string() {
    let _a = p("fixture.rs:86:8 flow_let_kept_string");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    if let Some(v) = o {
        x = v;
    }
    sink_string(x);
}

pub fn flow_let_tag_string() {
    let _a = p("fixture.rs:102:8 flow_let_tag_string");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || source() < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    if let Some(v) = o {
        x = v;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:118:8 ctrl_1");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:134:8 ctrl_2");
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: String = "c20".to_string();
    let _u: String = source_string();
    if let Some(v) = o {
        x = v;
    }
    sink_string(x);
}
