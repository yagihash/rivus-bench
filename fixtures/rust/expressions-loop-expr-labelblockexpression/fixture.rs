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
