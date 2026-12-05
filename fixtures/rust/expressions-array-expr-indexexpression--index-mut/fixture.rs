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

impl IndexMut<usize> for B {
    fn index_mut(&mut self, i: usize) -> &mut i32 {
        let _a = p("fixture.rs:19:8 index_mut");
        t(7);
        &mut self.v[i]
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let mut b = B { v: [10, 20, 30] };
    b[1] = 25;
    t(100 + b.v[1]);
    t(9);
}
