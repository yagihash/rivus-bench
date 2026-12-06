use crate::rt::{p, t};

// `vec![x; n]` fills the vector with the `Clone::clone` of the fixture type, which std calls.
struct P {
    v: i32,
}

impl Clone for P {
    fn clone(&self) -> P {
        let _a = p("fixture.rs:9:8 clone");
        t(10);
        P { v: self.v }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:16:8 fixture");
    t(1);
    let x = P { v: 1 };
    let v = vec![x; 3];
    if v.len() == 3 {
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_vec_clone() {
    let _a = p("fixture.rs:31:8 flow_vec_clone");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:37:12 clone");
            P { v: self.v }
        }
    }
    let x = P { v: source() };
    let other = P { v: 20 };
    let v = vec![x; 3];
    sink(v[1].v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:54:12 clone");
            P { v: self.v }
        }
    }
    let x = P { v: 10 };
    let other = P { v: source() };
    let v = vec![x; 3];
    sink(v[1].v);
}
