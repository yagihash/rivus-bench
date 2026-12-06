use crate::rt::{d, p, t};

// A function of the fixture that the last condition calls: it is a call made while the condition is being tested.
fn f(x: i32) -> Result<i32, i32> {
    let _a = p("fixture.rs:4:4 f");
    if d() {
        return Ok(x);
    }
    Err(x)
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    // Each condition of the chain ends the loop once: `cur` is None, `d()` is false, or `f` gives Err. The body advances `cur` and ends
    // the sequence at 2, so the loop is bounded. (The conditions are on one line: the checks want the `{` on the loop line.)
    let mut cur = Some(1);
    while let Some(x) = cur && d() && let Ok(y) = f(x) {
        t(2);
        if y < 2 {
            cur = Some(y + 1);
        } else {
            cur = None;
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_chain_first() {
    let _a = p("fixture.rs:33:8 flow_chain_first");
    let a1: i64 = source();
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_second() {
    let _a = p("fixture.rs:56:8 flow_chain_second");
    let a1: i64 = 10;
    let b1: i64 = source();
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_kept() {
    let _a = p("fixture.rs:79:8 flow_chain_kept");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_first_string() {
    let _a = p("fixture.rs:102:8 flow_chain_first_string");
    let a1: String = source_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn flow_chain_second_string() {
    let _a = p("fixture.rs:125:8 flow_chain_second_string");
    let a1: String = "c10".to_string();
    let b1: String = source_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn flow_chain_kept_string() {
    let _a = p("fixture.rs:148:8 flow_chain_kept_string");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:171:8 ctrl_1");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = source();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:194:8 ctrl_2");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let mut o1: Option<String> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<String> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = source_string();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink_string(x);
}
