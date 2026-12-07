use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_receiver_call() {
    let _a = p("fixture.rs:39:8 flow_receiver_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_receiver_generic() {
    let _a = p("fixture.rs:45:8 flow_receiver_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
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
            let _a = p("fixture.rs:68:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_receiver_closure() {
    let _a = p("fixture.rs:79:8 flow_receiver_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:82:18 closure");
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
                let _a = p("fixture.rs:98:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:118:8 CtxImplE::run");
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
                let _a = p("fixture.rs:134:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        sink(r);
    }
}

pub fn flow_receiver_iface() {
    let _a = p("fixture.rs:146:8 flow_receiver_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_receiver_field() {
    let _a = p("fixture.rs:157:8 flow_receiver_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:177:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_receiver_elem() {
    let _a = p("fixture.rs:188:8 flow_receiver_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
            let _a = p("fixture.rs:207:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:218:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_receiver_ref() {
    let _a = p("fixture.rs:223:8 flow_receiver_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:243:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:254:8 ctx_call_c");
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
            let _a = p("fixture.rs:270:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:281:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:287:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:293:8 ctx_gen_c");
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
            let _a = p("fixture.rs:310:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:321:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:324:18 closure");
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
                let _a = p("fixture.rs:340:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:360:8 CtxImplC::run");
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
                let _a = p("fixture.rs:376:16 FlCell::fl_get");
                format!("{}{}", self.v, Self::K)
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:388:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:399:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
            let _a = p("fixture.rs:419:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:430:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
            let _a = p("fixture.rs:449:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:460:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:465:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
            let _a = p("fixture.rs:485:12 FlCell::fl_get");
            format!("{}{}", self.v, Self::K)
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}
