use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_thread_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:15:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:24:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:33:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = ctx_src;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_thread() {
    let _a = p("fixture.rs:52:8 flow_eq_left_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:55:36 closure");
        ctx_thread_e(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_e(ctx_src: i64) {
    let _a = p("fixture.rs:63:8 ctx_mpsc_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:66:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:75:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:84:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = ctx_src;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_mpsc() {
    let _a = p("fixture.rs:103:8 flow_eq_left_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:109:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_e(ctx_v);
}

pub fn ctx_scope_e(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_scope_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:124:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:133:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:142:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = ctx_src;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_scope() {
    let _a = p("fixture.rs:161:8 flow_eq_left_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:164:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:166:29 closure");
            ctx_scope_e(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_c(ctx_src: i64) {
    let _a = p("fixture.rs:175:8 ctx_thread_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:178:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:187:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:196:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:215:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:218:36 closure");
        ctx_thread_c(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_c(ctx_src: i64) {
    let _a = p("fixture.rs:226:8 ctx_mpsc_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:229:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:238:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:247:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:266:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:272:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_c(ctx_v);
}

pub fn ctx_scope_c(ctx_src: i64) {
    let _a = p("fixture.rs:284:8 ctx_scope_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:287:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:296:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:305:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:324:8 ctrl_1_scope");
    let ctx_s = source();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:327:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:329:29 closure");
            ctx_scope_c(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_se(ctx_src: String) {
    let _a = p("fixture.rs:338:8 ctx_thread_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:341:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:350:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:359:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = ctx_src;
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_string_thread() {
    let _a = p("fixture.rs:378:8 flow_eq_left_string_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:381:36 closure");
        ctx_thread_se(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_se(ctx_src: String) {
    let _a = p("fixture.rs:389:8 ctx_mpsc_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:392:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:401:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:410:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = ctx_src;
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_string_mpsc() {
    let _a = p("fixture.rs:429:8 flow_eq_left_string_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:435:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_se(ctx_v);
}

pub fn ctx_scope_se(ctx_src: String) {
    let _a = p("fixture.rs:447:8 ctx_scope_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:450:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:459:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:468:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = ctx_src;
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_string_scope() {
    let _a = p("fixture.rs:487:8 flow_eq_left_string_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:490:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:492:29 closure");
            ctx_scope_se(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}

pub fn ctx_thread_sc(ctx_src: String) {
    let _a = p("fixture.rs:501:8 ctx_thread_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:504:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:513:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:522:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_2_thread() {
    let _a = p("fixture.rs:541:8 ctrl_2_thread");
    let ctx_s = source_string();
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:544:36 closure");
        ctx_thread_sc(ctx_s);
    });
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
}

pub fn ctx_mpsc_sc(ctx_src: String) {
    let _a = p("fixture.rs:552:8 ctx_mpsc_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:555:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:564:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:573:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_2_mpsc() {
    let _a = p("fixture.rs:592:8 ctrl_2_mpsc");
    let ctx_s = source_string();
    let ctx_ch = std::sync::mpsc::channel::<String>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:598:36 closure");
        let ctx_sent = ctx_tx.send(ctx_s);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_v = ctx_got.unwrap();
    let ctx_r = ctx_h.join();
    ctx_r.unwrap();
    ctx_mpsc_sc(ctx_v);
}

pub fn ctx_scope_sc(ctx_src: String) {
    let _a = p("fixture.rs:610:8 ctx_scope_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:613:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:622:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:631:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_2_scope() {
    let _a = p("fixture.rs:650:8 ctrl_2_scope");
    let ctx_s = source_string();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:653:25 closure");
        let ctx_h = s.spawn(|| {
            let _a = p("fixture.rs:655:29 closure");
            ctx_scope_sc(ctx_s);
        });
        let ctx_r = ctx_h.join();
        ctx_r.unwrap();
    });
}
