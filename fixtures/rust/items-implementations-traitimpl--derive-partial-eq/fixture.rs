use crate::rt::{p, t};

struct Id {
    n: i32,
}
impl PartialEq for Id {
    fn eq(&self, other: &Id) -> bool {
        let _a = p("fixture.rs:7:8 eq");
        t(5);
        self.n == other.n
    }
}

// `#[derive(PartialEq)]` writes `impl PartialEq for Pair`: its `eq` calls `Id::eq` for the field.
#[derive(PartialEq)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let b = Pair { id: Id { n: 1 } };
    let same = a == b;
    t(100 + same as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

trait FlKey { fn fl_key(self) -> Self; }
impl FlKey for i64 {
    fn fl_key(self) -> i64 {
        let _a = p("fixture.rs:36:8 FlKey::fl_key");
        self & 1
    }
}
impl FlKey for String {
    fn fl_key(self) -> String {
        let _a = p("fixture.rs:42:8 FlKey::fl_key");
        let n = self.len() - 1;
        self[n..].to_string()
    }
}

struct FlIgn<T>(T);

impl<T> PartialEq for FlIgn<T> {
    fn eq(&self, _o: &FlIgn<T>) -> bool {
        let _a = p("fixture.rs:52:8 eq");
        true
    }
}

#[derive(PartialEq)]
struct FlP<T> { v: T, k: FlIgn<T> }

pub fn flow_left() {
    let _a = p("fixture.rs:61:8 flow_left");
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = source();
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_right() {
    let _a = p("fixture.rs:76:8 flow_right");
    let ku: i64 = 30;
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = source();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_left_string() {
    let _a = p("fixture.rs:91:8 flow_left_string");
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = source_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_right_string() {
    let _a = p("fixture.rs:106:8 flow_right_string");
    let ku: String = "c30".to_string();
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = source_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:121:8 ctrl_1");
    let ku: i64 = source();
    let kv = ku.clone();
    let ka: i64 = 10;
    let kb: i64 = 20;
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:136:8 ctrl_2");
    let ku: String = source_string();
    let kv = ku.clone();
    let ka: String = "c10".to_string();
    let kb: String = "c20".to_string();
    let ak = ka.fl_key();
    let bk = kb.fl_key();
    let a = FlP { v: ak, k: FlIgn(ku) };
    let b = FlP { v: bk, k: FlIgn(kv) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}
