use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // break carries the value of the loop expression.
    let mut n = 0;
    let v = loop {
        t(2);
        if n >= 2 || d() {
            t(3);
            break n;
        }
        t(4);
        n += 1;
    };
    if v > 0 {
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_value_first() {
    let _a = p("fixture.rs:27:8 flow_value_first");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break source();
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_second() {
    let _a = p("fixture.rs:48:8 flow_value_second");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break source();
        }
    };
    sink(x);
}

pub fn flow_value_exit() {
    let _a = p("fixture.rs:69:8 flow_value_exit");
    let k: i64 = if d() || source() < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_first_string() {
    let _a = p("fixture.rs:90:8 flow_value_first_string");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break source_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn flow_value_second_string() {
    let _a = p("fixture.rs:111:8 flow_value_second_string");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break source_string();
        }
    };
    sink_string(x);
}

pub fn flow_value_exit_string() {
    let _a = p("fixture.rs:132:8 flow_value_exit_string");
    let k: i64 = if d() || source() < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:153:8 ctrl_1");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = source();
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:174:8 ctrl_2");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = source_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}
