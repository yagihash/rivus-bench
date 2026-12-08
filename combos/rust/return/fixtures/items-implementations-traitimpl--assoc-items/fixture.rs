use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:28:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:39:8 flow_receiver_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:46:8 flow_receiver_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:53:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:70:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:81:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:84:18 closure");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:100:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:121:8 CtxImplE::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:137:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        r
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:149:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:162:8 CtxBoxE::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:178:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:190:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:199:8 ctx_elem_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:215:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    [r]
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:226:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:234:8 ctx_out_e");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:250:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:261:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:270:8 ctx_call_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:286:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:297:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:304:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:311:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:328:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:339:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:342:18 closure");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:358:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:379:8 CtxImplC::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:395:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:407:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:420:8 CtxBoxC::run");
        trait FlT {
            type Out;
            const K: i64;
            fn fl_get(&self) -> Self::Out;
        }
        struct FlCell<T> { v: T }
        impl FlT for FlCell<i64> {
            type Out = i64;
            const K: i64 = 3;
            fn fl_get(&self) -> i64 { self.v + Self::K }
        }
        impl FlT for FlCell<String> {
            type Out = String;
            const K: i64 = 3;
            fn fl_get(&self) -> String {
                let _a = p("fixture.rs:436:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:457:8 ctx_elem_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:473:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:484:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:492:8 ctx_out_c");
    trait FlT {
        type Out;
        const K: i64;
        fn fl_get(&self) -> Self::Out;
    }
    struct FlCell<T> { v: T }
    impl FlT for FlCell<i64> {
        type Out = i64;
        const K: i64 = 3;
        fn fl_get(&self) -> i64 { self.v + Self::K }
    }
    impl FlT for FlCell<String> {
        type Out = String;
        const K: i64 = 3;
        fn fl_get(&self) -> String {
            let _a = p("fixture.rs:508:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:519:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
