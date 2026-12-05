use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // break with the label leaves the block, not a loop: what follows it in the block is skipped.
    'blk: {
        t(2);
        if d() {
            t(3);
            break 'blk;
        }
        t(4);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_block_end() {
    let _a = p("fixture.rs:22:8 flow_block_end");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = source();
    }
    sink(x);
}

pub fn flow_block_skip() {
    let _a = p("fixture.rs:36:8 flow_block_skip");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = source();
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_block_cond() {
    let _a = p("fixture.rs:50:8 flow_block_cond");
    let k: bool = d() || source() < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:64:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = source();
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}
