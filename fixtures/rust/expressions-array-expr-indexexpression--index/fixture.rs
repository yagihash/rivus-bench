use crate::rt::{d, p, t};
use std::ops::{Index, IndexMut};

// A type of the fixture with its own Index: `b[i]` calls index, or index_mut when it is assigned to (an implicit call).
struct B {
    v: [i32; 3],
}

impl Index<usize> for B {
    type Output = i32;
    fn index(&self, i: usize) -> &i32 {
        let _a = p("fixture.rs:11:8 index");
        t(6);
        &self.v[i]
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let b = B { v: [10, 20, 30] };
    t(100 + b[1]);
    t(9);
}
