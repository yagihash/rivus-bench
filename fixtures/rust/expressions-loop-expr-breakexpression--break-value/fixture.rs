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
