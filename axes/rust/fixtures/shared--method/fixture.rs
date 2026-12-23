use crate::rt::{p, sink, sink_string, source, source_string};

// shared--method: for each type a flow function and its control, which differs from it in one line.

#[derive(Default)]
struct RegInt {
    v: std::sync::Mutex<i64>,
}

impl RegInt {
    fn shared() -> &'static RegInt {
        let _a = p("fixture.rs:11:8 shared");
        #[allow(non_upper_case_globals)]
        static cell_int: std::sync::OnceLock<RegInt> = std::sync::OnceLock::new();
        cell_int.get_or_init(Default::default)
    }

    fn fresh() -> RegInt {
        let _a = p("fixture.rs:18:8 fresh");
        Default::default()
    }

    fn set(&self, v: i64) {
        let _a = p("fixture.rs:23:8 set");
        *self.v.lock().unwrap() = v;
    }

    fn get(&self) -> i64 {
        let _a = p("fixture.rs:28:8 get");
        self.v.lock().unwrap().clone()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:34:15 flow_int");
    RegInt::shared().set(source());
    sink(RegInt::shared().get());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:40:15 ctrl_int");
    RegInt::shared().set(source());
    sink(RegInt::fresh().get());
}

#[derive(Default)]
struct RegString {
    v: std::sync::Mutex<String>,
}

impl RegString {
    fn shared() -> &'static RegString {
        let _a = p("fixture.rs:52:8 shared");
        #[allow(non_upper_case_globals)]
        static cell_string: std::sync::OnceLock<RegString> = std::sync::OnceLock::new();
        cell_string.get_or_init(Default::default)
    }

    fn fresh() -> RegString {
        let _a = p("fixture.rs:59:8 fresh");
        Default::default()
    }

    fn set(&self, v: String) {
        let _a = p("fixture.rs:64:8 set");
        *self.v.lock().unwrap() = v;
    }

    fn get(&self) -> String {
        let _a = p("fixture.rs:69:8 get");
        self.v.lock().unwrap().clone()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:75:15 flow_string");
    RegString::shared().set(source_string());
    sink_string(RegString::shared().get());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:81:15 ctrl_string");
    RegString::shared().set(source_string());
    sink_string(RegString::fresh().get());
}
