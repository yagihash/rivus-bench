use crate::rt::{p, sink, sink_string, source, source_string};

// field--box-iface: for each type a flow function and its control, which differs from it in one line.

struct StInt {
    a: i64,
    b: i64,
}

struct SlotInt<T> {
    n: T,
}

trait GetterInt<T> {
    fn get(&self) -> &T;
}

impl<T> GetterInt<T> for SlotInt<T> {
    fn get(&self) -> &T {
        let _a = p("fixture.rs:19:8 get");
        &self.n
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let g: &dyn GetterInt<StInt> = &SlotInt { n: StInt { a: source(), b: 20 } };
    let g2: &dyn GetterInt<StInt> = &SlotInt { n: StInt { a: 20, b: 30 } };
    sink(g.get().a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let g: &dyn GetterInt<StInt> = &SlotInt { n: StInt { a: source(), b: 20 } };
    let g2: &dyn GetterInt<StInt> = &SlotInt { n: StInt { a: 20, b: 30 } };
    sink(g2.get().a.clone());
}

struct StString {
    a: String,
    b: String,
}

struct SlotString<T> {
    n: T,
}

trait GetterString<T> {
    fn get(&self) -> &T;
}

impl<T> GetterString<T> for SlotString<T> {
    fn get(&self) -> &T {
        let _a = p("fixture.rs:53:8 get");
        &self.n
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let g: &dyn GetterString<StString> = &SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    let g2: &dyn GetterString<StString> = &SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    sink_string(g.get().a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:66:15 ctrl_string");
    let g: &dyn GetterString<StString> = &SlotString { n: StString { a: source_string(), b: "c20".to_string() } };
    let g2: &dyn GetterString<StString> = &SlotString { n: StString { a: "c20".to_string(), b: "c30".to_string() } };
    sink_string(g2.get().a.clone());
}
