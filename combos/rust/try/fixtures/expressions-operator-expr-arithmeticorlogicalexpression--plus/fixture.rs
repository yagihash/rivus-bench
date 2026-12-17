use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_try_etryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_try_etryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:14:71 closure");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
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
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:152:71 closure");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_left_try_swallow() {
    let _a = p("fixture.rs:212:8 flow_left_try_swallow");
    let ctx_s = source();
    ctx_try_etryswallow(ctx_s);
}

pub fn ctx_try_etryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:218:8 ctx_try_etryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:220:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:228:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:233:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:240:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:245:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:255:16 add");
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
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_left_try_return() {
    let _a = p("fixture.rs:277:8 flow_left_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_etryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_ctryrethrow(ctx_src: i64) {
    let _a = p("fixture.rs:285:8 ctx_try_ctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:287:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:295:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:300:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:307:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:312:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:322:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn ctrl_1_try_rethrow() {
    let _a = p("fixture.rs:349:8 ctrl_1_try_rethrow");
    let ctx_s = source();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:352:42 closure");
        ctx_try_ctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_ctryrethrowq(ctx_src: i64) -> Result<(), u8> {
    let _a = p("fixture.rs:359:8 ctx_tryq_ctryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:367:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:372:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:379:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:384:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:394:12 add");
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
    let _a = p("fixture.rs:416:8 ctrl_1_try_rethrow_q");
    let ctx_s = source();
    let ctx_r = ctx_tryq_ctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_ctryswallow(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:423:8 ctx_try_ctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:425:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:433:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:438:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:445:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:450:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:460:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_1_try_swallow() {
    let _a = p("fixture.rs:485:8 ctrl_1_try_swallow");
    let ctx_s = source();
    ctx_try_ctryswallow(ctx_s);
}

pub fn ctx_try_ctryreturn(ctx_src: i64) -> i32 {
    let _a = p("fixture.rs:491:8 ctx_try_ctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:493:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:501:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:506:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:513:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:518:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:528:16 add");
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
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_1_try_return() {
    let _a = p("fixture.rs:550:8 ctrl_1_try_return");
    let ctx_s = source();
    let ctx_v = ctx_try_ctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_setryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:558:8 ctx_try_setryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:560:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:568:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:573:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:580:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:585:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:595:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn flow_left_string_try_rethrow() {
    let _a = p("fixture.rs:622:8 flow_left_string_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:625:42 closure");
        ctx_try_setryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_setryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:632:8 ctx_tryq_setryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:640:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:645:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:652:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:657:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:667:12 add");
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
    let _a = p("fixture.rs:689:8 flow_left_string_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_setryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_setryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:696:8 ctx_try_setryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:698:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:706:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:711:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:718:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:723:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:733:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn flow_left_string_try_swallow() {
    let _a = p("fixture.rs:758:8 flow_left_string_try_swallow");
    let ctx_s = source_string();
    ctx_try_setryswallow(ctx_s);
}

pub fn ctx_try_setryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:764:8 ctx_try_setryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:766:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:774:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:779:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:786:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:791:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:801:16 add");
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
    }));
    ctx_r.unwrap_or(0)
}

pub fn flow_left_string_try_return() {
    let _a = p("fixture.rs:823:8 flow_left_string_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_setryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}

pub fn ctx_try_sctryrethrow(ctx_src: String) {
    let _a = p("fixture.rs:831:8 ctx_try_sctryrethrow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:833:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:841:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:846:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:853:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:858:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:868:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => {}
        Err(ctx_e) => {
            std::panic::resume_unwind(ctx_e);
        }
    }
}

pub fn ctrl_2_try_rethrow() {
    let _a = p("fixture.rs:895:8 ctrl_2_try_rethrow");
    let ctx_s = source_string();
    let ctx_o = std::panic::catch_unwind(|| {
        let _a = p("fixture.rs:898:42 closure");
        ctx_try_sctryrethrow(ctx_s);
    });
    let _ = ctx_o.is_err();
}

pub fn ctx_tryq_sctryrethrowq(ctx_src: String) -> Result<(), u8> {
    let _a = p("fixture.rs:905:8 ctx_tryq_sctryrethrowq");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:913:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:918:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:925:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:930:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:940:12 add");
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
    let _a = p("fixture.rs:962:8 ctrl_2_try_rethrow_q");
    let ctx_s = source_string();
    let ctx_r = ctx_tryq_sctryrethrowq(ctx_s);
    let _ = ctx_r.is_err();
}

pub fn ctx_try_sctryswallow(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:969:8 ctx_try_sctryswallow");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:971:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:979:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:984:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:991:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:996:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1006:16 add");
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
        std::panic::resume_unwind(Box::new(0u8))
    }));
    match ctx_r {
        Ok(_) => 1,
        Err(_) => 0,
    }
}

pub fn ctrl_2_try_swallow() {
    let _a = p("fixture.rs:1031:8 ctrl_2_try_swallow");
    let ctx_s = source_string();
    ctx_try_sctryswallow(ctx_s);
}

pub fn ctx_try_sctryreturn(ctx_src: String) -> i32 {
    let _a = p("fixture.rs:1037:8 ctx_try_sctryreturn");
    let ctx_r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:1039:71 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1047:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1052:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1059:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1064:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1074:16 add");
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
    }));
    ctx_r.unwrap_or(0)
}

pub fn ctrl_2_try_return() {
    let _a = p("fixture.rs:1096:8 ctrl_2_try_return");
    let ctx_s = source_string();
    let ctx_v = ctx_try_sctryreturn(ctx_s);
    let ctx_w = ctx_v + 1;
    let _ = ctx_w;
}
