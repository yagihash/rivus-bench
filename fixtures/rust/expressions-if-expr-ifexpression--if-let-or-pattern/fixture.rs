use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = Some(1);
    if d() {
        o = Some(2);
    }
    if d() {
        o = Some(3);
    }
    // The pattern has alternatives: the branch is taken when either one matches (`Some(1)` or `Some(2)`), and the `else` branch when none does (`Some(3)`).
    if let Some(1) | Some(2) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:26:8 flow_or_ok");
    let a: i64 = source();
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:49:8 flow_or_err");
    let a: i64 = 10;
    let b: i64 = source();
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn flow_or_ok_string() {
    let _a = p("fixture.rs:72:8 flow_or_ok_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: String = "c30".to_string();
    let x: String = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        String::new()
    };
    sink_string(x);
}

pub fn flow_or_err_string() {
    let _a = p("fixture.rs:95:8 flow_or_err_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: String = "c30".to_string();
    let x: String = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        String::new()
    };
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:118:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = source();
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:141:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let o: Option<Result<String, String>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: String = source_string();
    let x: String = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        String::new()
    };
    sink_string(x);
}
