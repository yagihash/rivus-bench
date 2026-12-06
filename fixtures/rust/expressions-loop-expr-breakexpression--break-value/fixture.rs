use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // break with a label and a value leaves a labeled block; the value is the value of the block.
    let v = 'blk: {
        t(2);
        if d() {
            t(3);
            break 'blk 1;
        }
        t(4);
        2
    };
    if v > 1 {
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_value_break() {
    let _a = p("fixture.rs:26:8 flow_value_break");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b source();
        }
        20
    };
    sink(x);
}

pub fn flow_value_tail() {
    let _a = p("fixture.rs:39:8 flow_value_tail");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        source()
    };
    sink(x);
}

pub fn flow_value_cond() {
    let _a = p("fixture.rs:52:8 flow_value_cond");
    let k: bool = d() || source() < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn flow_value_break_string() {
    let _a = p("fixture.rs:65:8 flow_value_break_string");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let x: String = 'b: {
        if k {
            break 'b source_string();
        }
        "c20".to_string()
    };
    sink_string(x);
}

pub fn flow_value_tail_string() {
    let _a = p("fixture.rs:78:8 flow_value_tail_string");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let x: String = 'b: {
        if k {
            break 'b "c10".to_string();
        }
        source_string()
    };
    sink_string(x);
}

pub fn flow_value_cond_string() {
    let _a = p("fixture.rs:91:8 flow_value_cond_string");
    let k: bool = d() || source() < 0;
    let _u: String = "c40".to_string();
    let x: String = 'b: {
        if k {
            break 'b "c10".to_string();
        }
        "c20".to_string()
    };
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:104:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let _u: i64 = source();
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:117:8 ctrl_2");
    let k: bool = d() || 30 < 0;
    let _u: String = source_string();
    let x: String = 'b: {
        if k {
            break 'b "c10".to_string();
        }
        "c20".to_string()
    };
    sink_string(x);
}
