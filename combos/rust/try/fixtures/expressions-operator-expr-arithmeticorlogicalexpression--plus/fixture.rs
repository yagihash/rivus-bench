use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:14:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:22:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:27:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:34:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:39:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:49:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn flow_left_try_rethrow() {
    let _a = p("fixture.rs:76:8 flow_left_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:79:42 closure");
        ctx_try_etryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_etryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:86:8 ctx_tryq_etryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:94:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:99:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:106:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:111:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:121:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_left_try_rethrow_q() {
    let _a = p("fixture.rs:143:8 flow_left_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_etryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_etryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:150:8 ctx_try_etryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:152:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:160:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:165:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:172:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:177:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:187:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_left_try_swallow() {
    let _a = p("fixture.rs:215:8 flow_left_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:221:8 ctx_try_etryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:223:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:231:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:236:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:243:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:248:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:258:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_left_try_return() {
    let _a = p("fixture.rs:282:8 flow_left_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:290:8 ctx_try_ctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:292:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:300:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:305:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:312:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:317:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:327:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn ctrl_1_try_rethrow() {
    let _a = p("fixture.rs:354:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:357:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:364:8 ctx_tryq_ctryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:372:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:377:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:384:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:389:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:399:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let r = a + &b;
    let d: i64 = 40;
    let e: i64 = 50;
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink(o);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_1_try_rethrow_q() {
    let _a = p("fixture.rs:421:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:428:8 ctx_try_ctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:430:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:438:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:443:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:450:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:455:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:465:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:493:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:499:8 ctx_try_ctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:501:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:509:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:514:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:521:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:526:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:536:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink(o);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:560:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:568:8 ctx_try_setryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:570:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:578:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:583:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:590:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:595:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:605:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _k = "c30".to_string();
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn flow_left_string_try_rethrow() {
    let _a = p("fixture.rs:632:8 flow_left_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:635:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:642:8 ctx_tryq_setryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:650:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:655:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:662:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:667:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:677:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn flow_left_string_try_rethrow_q() {
    let _a = p("fixture.rs:699:8 flow_left_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:706:8 ctx_try_setryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:708:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:716:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:721:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:728:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:733:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:743:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _k = "c30".to_string();
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_left_string_try_swallow() {
    let _a = p("fixture.rs:771:8 flow_left_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:777:8 ctx_try_setryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:779:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:787:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:792:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:799:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:804:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:814:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _k = "c30".to_string();
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn flow_left_string_try_return() {
    let _a = p("fixture.rs:838:8 flow_left_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:846:8 ctx_try_sctryrethrow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:848:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:856:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:861:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:868:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:873:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:883:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _k = ctx_src;
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    if let Err(ctx_e) = ctx_r {
        std::panic::resume_unwind(ctx_e);
    }
}

pub fn ctrl_2_try_rethrow() {
    let _a = p("fixture.rs:910:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:913:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:920:8 ctx_tryq_sctryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:928:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:933:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:940:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:945:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:955:12 add");
            let v = self.0.plus(&o.0);
            OvW(v)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let r = a + &b;
    let d: String = "c40".to_string();
    let e: String = "c50".to_string();
    let x = OvW(d);
    let y = OvW(e);
    let q = x + y;
    let o = r.join(q.0);
    sink_string(o);
    let ctx_x: Result<(), u8> = Err(0);
    ctx_x?;
    Ok(())
}

pub fn ctrl_2_try_rethrow_q() {
    let _a = p("fixture.rs:977:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:984:8 ctx_try_sctryswallow");
    let ctx_cl = || -> u8 {
        let _a = p("fixture.rs:986:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:994:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:999:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1006:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1011:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1021:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _k = ctx_src;
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        let ctx_b: Box<dyn std::any::Any + Send> = Box::new(0u8);
        std::panic::resume_unwind(ctx_b)
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:1049:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:1055:8 ctx_try_sctryreturn");
    let ctx_cl = || {
        let _a = p("fixture.rs:1057:18 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1065:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1070:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1077:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1082:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1092:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _k = ctx_src;
        let r = a + &b;
        let d: String = "c40".to_string();
        let e: String = "c50".to_string();
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        sink_string(o);
        return 1;
    };
    let ctx_u = std::panic::AssertUnwindSafe(ctx_cl);
    let ctx_r = std::panic::catch_unwind(ctx_u);
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:1116:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}
