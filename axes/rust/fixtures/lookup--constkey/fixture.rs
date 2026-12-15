use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--constkey: for each type a flow function and its control, which differs from it in one line.

struct SlotInt {
    k: &'static str,
    v: i64,
}

struct StoreInt {
    slots: Vec<SlotInt>,
}

impl StoreInt {
    fn set(&mut self, k: &str, v: i64) {
        let _a = p("fixture.rs:15:8 set");
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                self.slots[i].v = v.clone();
            }
        }
    }

    fn get(&self, k: &str) -> i64 {
        let _a = p("fixture.rs:24:8 get");
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                return self.slots[i].v.clone();
            }
        }
        30
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:35:15 flow_int");
    let mut s = StoreInt { slots: vec![SlotInt { k: "a", v: 30 }, SlotInt { k: "b", v: 30 }] };
    s.set("a", source());
    s.set("b", 20);
    sink(s.get("a"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:43:15 ctrl_int");
    let mut s = StoreInt { slots: vec![SlotInt { k: "a", v: 30 }, SlotInt { k: "b", v: 30 }] };
    s.set("a", source());
    s.set("b", 20);
    sink(s.get("b"));
}

struct SlotString {
    k: &'static str,
    v: String,
}

struct StoreString {
    slots: Vec<SlotString>,
}

impl StoreString {
    fn set(&mut self, k: &str, v: String) {
        let _a = p("fixture.rs:61:8 set");
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                self.slots[i].v = v.clone();
            }
        }
    }

    fn get(&self, k: &str) -> String {
        let _a = p("fixture.rs:70:8 get");
        for i in 0..self.slots.len() {
            if self.slots[i].k == k {
                return self.slots[i].v.clone();
            }
        }
        "c30".to_string()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:81:15 flow_string");
    let mut s = StoreString { slots: vec![SlotString { k: "a", v: "c30".to_string() }, SlotString { k: "b", v: "c30".to_string() }] };
    s.set("a", source_string());
    s.set("b", "c20".to_string());
    sink_string(s.get("a"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:89:15 ctrl_string");
    let mut s = StoreString { slots: vec![SlotString { k: "a", v: "c30".to_string() }, SlotString { k: "b", v: "c30".to_string() }] };
    s.set("a", source_string());
    s.set("b", "c20".to_string());
    sink_string(s.get("b"));
}
