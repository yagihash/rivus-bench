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

use crate::rt::{sink, source};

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

pub fn ctrl_1() {
    let _a = p("fixture.rs:65:8 ctrl_1");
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
