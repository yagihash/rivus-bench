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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_vec_clone() {
    let _a = p("fixture.rs:31:8 flow_vec_clone");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:37:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: source() };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_string() {
    let _a = p("fixture.rs:49:8 flow_vec_clone_string");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:55:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: source_string() };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:67:8 ctrl_1");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:73:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: source() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:85:8 ctrl_2");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:91:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: source_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}
