use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops. `get` borrows the value: a value that is made in the expression that calls it is a temporary.
struct D {
    id: i32,
}

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:10:8 drop");
        t(self.id);
    }
}

impl D {
    fn get(&self, ok: bool) -> Option<i32> {
        let _a = p("fixture.rs:17:8 get");
        if ok { Some(self.id) } else { None }
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    // Each condition fails once. The temporary of a `let` is dropped before the `else` branch, or at the end of the block.
    if let Some(_a) = (D { id: 11 }).get(d())
        && d()
        && let Some(_b) = (D { id: 12 }).get(d())
    {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_chain_first() {
    let _a = p("fixture.rs:42:8 flow_chain_first");
    let a1: i64 = source();
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_second() {
    let _a = p("fixture.rs:64:8 flow_chain_second");
    let a1: i64 = 10;
    let b1: i64 = source();
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_kept() {
    let _a = p("fixture.rs:86:8 flow_chain_kept");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn flow_chain_first_string() {
    let _a = p("fixture.rs:108:8 flow_chain_first_string");
    let a1: String = source_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn flow_chain_second_string() {
    let _a = p("fixture.rs:130:8 flow_chain_second_string");
    let a1: String = "c10".to_string();
    let b1: String = source_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn flow_chain_kept_string() {
    let _a = p("fixture.rs:152:8 flow_chain_kept_string");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:174:8 ctrl_1");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let o1: Option<i64> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:196:8 ctrl_2");
    let a1: String = "c10".to_string();
    let b1: String = "c20".to_string();
    let o1: Option<String> = if d() {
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
    if let Some(a) = o1 && let Some(b) = o2 {
        x = a + &b;
    }
    sink_string(x);
}
