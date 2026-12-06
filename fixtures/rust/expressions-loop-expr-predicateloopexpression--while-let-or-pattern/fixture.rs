use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop goes on while one of the alternatives matches; it ends at the 3, which matches none.
    let mut v = vec![3, 1, 2];
    while let Some(1 | 2) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:21:8 flow_or_ok");
    let a: i64 = source();
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:44:8 flow_or_err");
    let a: i64 = 10;
    let b: i64 = source();
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_or_skip() {
    let _a = p("fixture.rs:67:8 flow_or_skip");
    let a: i64 = 10;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_or_ok_string() {
    let _a = p("fixture.rs:90:8 flow_or_ok_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn flow_or_err_string() {
    let _a = p("fixture.rs:113:8 flow_or_err_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn flow_or_skip_string() {
    let _a = p("fixture.rs:136:8 flow_or_skip_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:159:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = source();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:182:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let mut o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: String = "c30".to_string();
    let _u: String = source_string();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink_string(x);
}
