use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:21:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:26:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:33:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:38:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:48:12 add");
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
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:67:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_left_call_generic() {
    let _a = p("fixture.rs:73:8 flow_left_call_generic");
    let ctx_s = source();
    ctx_call_ecallgeneric(ctx_s);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:86:8 CtxImplECallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:94:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:99:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:106:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:111:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:121:16 add");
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
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:141:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_left_call_iface() {
    let _a = p("fixture.rs:148:8 flow_left_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:154:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:157:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:165:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:170:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:177:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:182:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:192:16 add");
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
    };
    ctx_cl_in();
}

pub fn flow_left_call_closure() {
    let _a = p("fixture.rs:213:8 flow_left_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:219:8 ctx_call_egenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:227:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:232:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:239:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:244:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:254:12 add");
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
}

pub fn flow_left_generic_call() {
    let _a = p("fixture.rs:273:8 flow_left_generic_call");
    let ctx_s = source();
    ctx_gen_egenericcall(ctx_s);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:279:8 ctx_gen_egenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_egenericcall_in(ctx_s_in);
}

trait CtxRunnerEGenericIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEGenericIfaceIn;

impl CtxRunnerEGenericIfaceIn for CtxImplEGenericIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:293:8 CtxImplEGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:301:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:306:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:313:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:318:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:328:16 add");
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
    }
}

pub fn flow_left_generic_iface() {
    let _a = p("fixture.rs:348:8 flow_left_generic_iface");
    let ctx_s = source();
    ctx_gen_egenericiface(ctx_s);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:354:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_left_generic_closure() {
    let _a = p("fixture.rs:362:8 flow_left_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:368:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:372:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:380:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:385:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:392:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:397:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:407:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:428:8 ctx_call_eifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:436:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:441:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:448:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:453:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:463:12 add");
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
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:489:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_eifacecall_in(ctx_s_in);
    }
}

pub fn flow_left_iface_call() {
    let _a = p("fixture.rs:496:8 flow_left_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:503:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:512:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:517:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:524:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:529:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:539:12 add");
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
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:565:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_eifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_left_iface_generic() {
    let _a = p("fixture.rs:572:8 flow_left_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceGeneric = &CtxImplEIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerEIfaceClosure {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceClosure;

impl CtxRunnerEIfaceClosure for CtxImplEIfaceClosure {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:586:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:589:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:597:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:602:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:609:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:614:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:624:20 add");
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
        };
        ctx_cl_in();
    }
}

pub fn flow_left_iface_closure() {
    let _a = p("fixture.rs:646:8 flow_left_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:653:8 ctx_call_eclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:661:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:666:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:673:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:678:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:688:12 add");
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
}

pub fn flow_left_closure_call() {
    let _a = p("fixture.rs:707:8 flow_left_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:710:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_eclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:718:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:727:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:732:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:739:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:744:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:754:12 add");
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
}

pub fn flow_left_closure_generic() {
    let _a = p("fixture.rs:773:8 flow_left_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:776:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_eclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerEClosureIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEClosureIfaceIn;

impl CtxRunnerEClosureIfaceIn for CtxImplEClosureIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:791:8 CtxImplEClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:799:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:804:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:811:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:816:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:826:16 add");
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
    }
}

pub fn flow_left_closure_iface() {
    let _a = p("fixture.rs:846:8 flow_left_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:849:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxEFieldClosure {
    f: i64,
}

pub fn flow_left_field_closure() {
    let _a = p("fixture.rs:862:8 flow_left_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:869:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:877:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:882:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:889:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:894:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:904:16 add");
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
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_left_closure_field() {
    let _a = p("fixture.rs:929:8 flow_left_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:932:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:944:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:949:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:956:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:961:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:971:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerEFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEFieldIfaceIn;

impl CtxRunnerEFieldIfaceIn for CtxImplEFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:999:8 CtxImplEFieldIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1007:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1012:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1019:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1024:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1034:16 add");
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
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_left_field_iface() {
    let _a = p("fixture.rs:1058:8 flow_left_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldIface { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxEIfaceFieldIn {
    f: i64,
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1080:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1092:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1097:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1104:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1109:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1119:16 add");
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
    }
}

pub fn flow_left_iface_field() {
    let _a = p("fixture.rs:1139:8 flow_left_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1146:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref_closure() {
    let _a = p("fixture.rs:1151:8 flow_left_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1158:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1166:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1171:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1178:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1183:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1193:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1214:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_left_closure_ref() {
    let _a = p("fixture.rs:1219:8 flow_left_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1222:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1234:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1239:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1246:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1251:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1261:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerERefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplERefIfaceIn;

impl CtxRunnerERefIfaceIn for CtxImplERefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1289:8 CtxImplERefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1297:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1302:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1309:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1314:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1324:16 add");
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
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1344:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref_iface() {
    let _a = p("fixture.rs:1349:8 flow_left_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_eifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1360:8 ctx_store_eifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1372:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1384:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1389:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1396:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1401:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1411:16 add");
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
    }
}

pub fn flow_left_iface_ref() {
    let _a = p("fixture.rs:1431:8 flow_left_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_left_closure_closure() {
    let _a = p("fixture.rs:1438:8 flow_left_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1441:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1444:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:1452:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:1457:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:1464:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:1469:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:1479:20 add");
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
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerEIfaceIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEIfaceIfaceIn;

impl CtxRunnerEIfaceIfaceIn for CtxImplEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1509:8 CtxImplEIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1517:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1522:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1529:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1534:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1544:16 add");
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
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1571:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_left_iface_iface() {
    let _a = p("fixture.rs:1579:8 flow_left_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1586:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1595:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1600:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1607:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1612:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1622:12 add");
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
}

pub fn flow_left_generic_generic() {
    let _a = p("fixture.rs:1641:8 flow_left_generic_generic");
    let ctx_s = source();
    ctx_gen_egenericgeneric(ctx_s);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1647:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_egenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1654:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1663:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1668:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1675:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1680:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1690:12 add");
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
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:1709:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ccallgeneric_in(ctx_s_in);
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:1715:8 ctrl_1_call_generic");
    let ctx_s = source();
    ctx_call_ccallgeneric(ctx_s);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1728:8 CtxImplCCallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1736:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1741:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1748:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1753:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1763:16 add");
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
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:1783:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:1790:8 ctrl_1_call_iface");
    let ctx_s = source();
    ctx_call_ccalliface(ctx_s);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:1796:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1799:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1807:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1812:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1819:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1824:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1834:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:1855:8 ctrl_1_call_closure");
    let ctx_s = source();
    ctx_call_ccallclosure(ctx_s);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:1861:8 ctx_call_cgenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1869:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1874:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1881:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1886:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1896:12 add");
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
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:1915:8 ctrl_1_generic_call");
    let ctx_s = source();
    ctx_gen_cgenericcall(ctx_s);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1921:8 ctx_gen_cgenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_cgenericcall_in(ctx_s_in);
}

trait CtxRunnerCGenericIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCGenericIfaceIn;

impl CtxRunnerCGenericIfaceIn for CtxImplCGenericIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1935:8 CtxImplCGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1943:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1948:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1955:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1960:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1970:16 add");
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
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:1990:8 ctrl_1_generic_iface");
    let ctx_s = source();
    ctx_gen_cgenericiface(ctx_s);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1996:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:2004:8 ctrl_1_generic_closure");
    let ctx_s = source();
    ctx_gen_cgenericclosure(ctx_s);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2010:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2014:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2022:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2027:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2034:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2039:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2049:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:2070:8 ctx_call_cifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2078:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2083:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2090:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2095:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2105:12 add");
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
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:2131:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_cifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:2138:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2145:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2154:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2159:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2166:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2171:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2181:12 add");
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
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:2207:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_cifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:2214:8 ctrl_1_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceGeneric = &CtxImplCIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerCIfaceClosure {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceClosure;

impl CtxRunnerCIfaceClosure for CtxImplCIfaceClosure {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:2228:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2231:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:2239:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:2244:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:2251:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:2256:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:2266:20 add");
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
        };
        ctx_cl_in();
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:2288:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:2295:8 ctx_call_cclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2303:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2308:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2315:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2320:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2330:12 add");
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
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:2349:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:2352:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_cclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2360:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2369:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2374:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2381:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2386:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2396:12 add");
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
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:2415:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:2418:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_cclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerCClosureIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCClosureIfaceIn;

impl CtxRunnerCClosureIfaceIn for CtxImplCClosureIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2433:8 CtxImplCClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2441:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2446:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2453:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2458:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2468:16 add");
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
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:2488:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:2491:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCClosureIfaceIn = &CtxImplCClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxCFieldClosure {
    f: i64,
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:2504:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2511:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2519:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2524:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2531:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2536:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2546:16 add");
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
    };
    ctx_cl_in();
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:2571:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:2574:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2586:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2591:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2598:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2603:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2613:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerCFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCFieldIfaceIn;

impl CtxRunnerCFieldIfaceIn for CtxImplCFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2641:8 CtxImplCFieldIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2649:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2654:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2661:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2666:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2676:16 add");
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
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:2700:8 ctrl_1_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldIface { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxCIfaceFieldIn {
    f: i64,
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:2722:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2734:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2739:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2746:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2751:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2761:16 add");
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
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:2781:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_crefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:2788:8 ctx_store_crefclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:2793:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2800:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2808:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2813:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2820:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2825:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2835:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_store_cclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:2856:8 ctx_store_cclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:2861:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:2864:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2876:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2881:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2888:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2893:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2903:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerCRefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCRefIfaceIn;

impl CtxRunnerCRefIfaceIn for CtxImplCRefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2931:8 CtxImplCRefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2939:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2944:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2951:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2956:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2966:16 add");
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
    }
}

pub fn ctx_store_crefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:2986:8 ctx_store_crefiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:2991:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_cifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:3002:8 ctx_store_cifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:3014:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3026:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3031:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3038:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3043:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3053:16 add");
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
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:3073:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:3080:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:3083:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:3086:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:3094:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:3099:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:3106:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:3111:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:3121:20 add");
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
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerCIfaceIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCIfaceIfaceIn;

impl CtxRunnerCIfaceIfaceIn for CtxImplCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:3151:8 CtxImplCIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3159:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3164:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3171:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3176:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3186:16 add");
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
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:3213:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:3221:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:3228:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3237:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3242:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3249:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3254:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3264:12 add");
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
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:3283:8 ctrl_1_generic_generic");
    let ctx_s = source();
    ctx_gen_cgenericgeneric(ctx_s);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:3289:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_cgenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_secallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:3296:8 ctx_gen_secallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3305:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3310:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3317:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3322:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3332:12 add");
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
}

pub fn ctx_call_secallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:3351:8 ctx_call_secallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_secallgeneric_in(ctx_s_in);
}

pub fn flow_left_string_call_generic() {
    let _a = p("fixture.rs:3357:8 flow_left_string_call_generic");
    let ctx_s = source_string();
    ctx_call_secallgeneric(ctx_s);
}

trait CtxRunnerSECallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSECallIfaceIn;

impl CtxRunnerSECallIfaceIn for CtxImplSECallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3370:8 CtxImplSECallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3378:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3383:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3390:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3395:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3405:16 add");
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
    }
}

pub fn ctx_call_secalliface(ctx_arg: String) {
    let _a = p("fixture.rs:3425:8 ctx_call_secalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSECallIfaceIn = &CtxImplSECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_left_string_call_iface() {
    let _a = p("fixture.rs:3432:8 flow_left_string_call_iface");
    let ctx_s = source_string();
    ctx_call_secalliface(ctx_s);
}

pub fn ctx_call_secallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:3438:8 ctx_call_secallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:3441:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3449:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3454:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3461:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3466:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3476:16 add");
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
    };
    ctx_cl_in();
}

pub fn flow_left_string_call_closure() {
    let _a = p("fixture.rs:3497:8 flow_left_string_call_closure");
    let ctx_s = source_string();
    ctx_call_secallclosure(ctx_s);
}

pub fn ctx_call_segenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:3503:8 ctx_call_segenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3511:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3516:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3523:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3528:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3538:12 add");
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
}

pub fn flow_left_string_generic_call() {
    let _a = p("fixture.rs:3557:8 flow_left_string_generic_call");
    let ctx_s = source_string();
    ctx_gen_segenericcall(ctx_s);
}

pub fn ctx_gen_segenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:3563:8 ctx_gen_segenericcall");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_segenericcall_in(ctx_s_in);
}

trait CtxRunnerSEGenericIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEGenericIfaceIn;

impl CtxRunnerSEGenericIfaceIn for CtxImplSEGenericIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3577:8 CtxImplSEGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3585:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3590:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3597:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3602:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3612:16 add");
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
    }
}

pub fn flow_left_string_generic_iface() {
    let _a = p("fixture.rs:3632:8 flow_left_string_generic_iface");
    let ctx_s = source_string();
    ctx_gen_segenericiface(ctx_s);
}

pub fn ctx_gen_segenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:3638:8 ctx_gen_segenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEGenericIfaceIn = &CtxImplSEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_left_string_generic_closure() {
    let _a = p("fixture.rs:3646:8 flow_left_string_generic_closure");
    let ctx_s = source_string();
    ctx_gen_segenericclosure(ctx_s);
}

pub fn ctx_gen_segenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:3652:8 ctx_gen_segenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:3656:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3664:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3669:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3676:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3681:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3691:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_call_seifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:3712:8 ctx_call_seifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3720:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3725:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3732:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3737:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3747:12 add");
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
}

trait CtxRunnerSEIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceCall;

impl CtxRunnerSEIfaceCall for CtxImplSEIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:3773:8 CtxImplSEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_seifacecall_in(ctx_s_in);
    }
}

pub fn flow_left_string_iface_call() {
    let _a = p("fixture.rs:3780:8 flow_left_string_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceCall = &CtxImplSEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_seifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:3787:8 ctx_gen_seifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3796:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3801:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3808:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3813:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3823:12 add");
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
}

trait CtxRunnerSEIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceGeneric;

impl CtxRunnerSEIfaceGeneric for CtxImplSEIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:3849:8 CtxImplSEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_seifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_left_string_iface_generic() {
    let _a = p("fixture.rs:3856:8 flow_left_string_iface_generic");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceGeneric = &CtxImplSEIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerSEIfaceClosure {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceClosure;

impl CtxRunnerSEIfaceClosure for CtxImplSEIfaceClosure {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:3870:8 CtxImplSEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:3873:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:3881:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:3886:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:3893:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:3898:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:3908:20 add");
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
        };
        ctx_cl_in();
    }
}

pub fn flow_left_string_iface_closure() {
    let _a = p("fixture.rs:3930:8 flow_left_string_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceClosure = &CtxImplSEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_seclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:3937:8 ctx_call_seclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3945:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3950:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3957:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3962:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3972:12 add");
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
}

pub fn flow_left_string_closure_call() {
    let _a = p("fixture.rs:3991:8 flow_left_string_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:3994:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_seclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_seclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:4002:8 ctx_gen_seclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:4011:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:4016:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:4023:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:4028:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:4038:12 add");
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
}

pub fn flow_left_string_closure_generic() {
    let _a = p("fixture.rs:4057:8 flow_left_string_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:4060:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_seclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerSEClosureIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEClosureIfaceIn;

impl CtxRunnerSEClosureIfaceIn for CtxImplSEClosureIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:4075:8 CtxImplSEClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4083:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4088:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4095:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4100:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4110:16 add");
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
    }
}

pub fn flow_left_string_closure_iface() {
    let _a = p("fixture.rs:4130:8 flow_left_string_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:4133:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEClosureIfaceIn = &CtxImplSEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSEFieldClosure {
    f: String,
}

pub fn flow_left_string_field_closure() {
    let _a = p("fixture.rs:4146:8 flow_left_string_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:4153:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4161:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4166:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4173:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4178:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4188:16 add");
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
    };
    ctx_cl_in();
}

struct CtxBoxSEClosureFieldIn {
    f: String,
}

pub fn flow_left_string_closure_field() {
    let _a = p("fixture.rs:4213:8 flow_left_string_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:4216:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4228:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4233:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4240:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4245:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4255:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerSEFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEFieldIfaceIn;

impl CtxRunnerSEFieldIfaceIn for CtxImplSEFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:4283:8 CtxImplSEFieldIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4291:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4296:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4303:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4308:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4318:16 add");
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
    }
}

struct CtxBoxSEFieldIface {
    f: String,
}

pub fn flow_left_string_field_iface() {
    let _a = p("fixture.rs:4342:8 flow_left_string_field_iface");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldIface { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEFieldIfaceIn = &CtxImplSEFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxSEIfaceFieldIn {
    f: String,
}

trait CtxRunnerSEIfaceField {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceField;

impl CtxRunnerSEIfaceField for CtxImplSEIfaceField {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:4364:8 CtxImplSEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4376:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4381:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4388:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4393:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4403:16 add");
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
    }
}

pub fn flow_left_string_iface_field() {
    let _a = p("fixture.rs:4423:8 flow_left_string_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceField = &CtxImplSEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_serefclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:4430:8 ctx_store_serefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref_closure() {
    let _a = p("fixture.rs:4435:8 flow_left_string_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:4442:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4450:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4455:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4462:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4467:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4477:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_store_seclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:4498:8 ctx_store_seclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_left_string_closure_ref() {
    let _a = p("fixture.rs:4503:8 flow_left_string_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:4506:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4518:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4523:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4530:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4535:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4545:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerSERefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSERefIfaceIn;

impl CtxRunnerSERefIfaceIn for CtxImplSERefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:4573:8 CtxImplSERefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4581:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4586:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4593:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4598:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4608:16 add");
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
    }
}

pub fn ctx_store_serefiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:4628:8 ctx_store_serefiface");
    *ctx_p = ctx_v;
}

pub fn flow_left_string_ref_iface() {
    let _a = p("fixture.rs:4633:8 flow_left_string_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSERefIfaceIn = &CtxImplSERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_seifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:4644:8 ctx_store_seifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSEIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceRef;

impl CtxRunnerSEIfaceRef for CtxImplSEIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:4656:8 CtxImplSEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4668:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4673:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4680:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4685:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4695:16 add");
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
    }
}

pub fn flow_left_string_iface_ref() {
    let _a = p("fixture.rs:4715:8 flow_left_string_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceRef = &CtxImplSEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_left_string_closure_closure() {
    let _a = p("fixture.rs:4722:8 flow_left_string_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:4725:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:4728:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:4736:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:4741:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:4748:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:4753:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:4763:20 add");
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
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerSEIfaceIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEIfaceIfaceIn;

impl CtxRunnerSEIfaceIfaceIn for CtxImplSEIfaceIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:4793:8 CtxImplSEIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:4801:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:4806:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:4813:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:4818:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:4828:16 add");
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
    }
}

trait CtxRunnerSEIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceIface;

impl CtxRunnerSEIfaceIface for CtxImplSEIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:4855:8 CtxImplSEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEIfaceIfaceIn = &CtxImplSEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_left_string_iface_iface() {
    let _a = p("fixture.rs:4863:8 flow_left_string_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceIface = &CtxImplSEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_segenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:4870:8 ctx_gen_segenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:4879:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:4884:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:4891:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:4896:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:4906:12 add");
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
}

pub fn flow_left_string_generic_generic() {
    let _a = p("fixture.rs:4925:8 flow_left_string_generic_generic");
    let ctx_s = source_string();
    ctx_gen_segenericgeneric(ctx_s);
}

pub fn ctx_gen_segenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:4931:8 ctx_gen_segenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_segenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_sccallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:4938:8 ctx_gen_sccallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:4947:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:4952:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:4959:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:4964:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:4974:12 add");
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
}

pub fn ctx_call_sccallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:4993:8 ctx_call_sccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_sccallgeneric_in(ctx_s_in);
}

pub fn ctrl_2_call_generic() {
    let _a = p("fixture.rs:4999:8 ctrl_2_call_generic");
    let ctx_s = source_string();
    ctx_call_sccallgeneric(ctx_s);
}

trait CtxRunnerSCCallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCCallIfaceIn;

impl CtxRunnerSCCallIfaceIn for CtxImplSCCallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:5012:8 CtxImplSCCallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5020:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5025:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5032:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5037:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5047:16 add");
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
    }
}

pub fn ctx_call_sccalliface(ctx_arg: String) {
    let _a = p("fixture.rs:5067:8 ctx_call_sccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCCallIfaceIn = &CtxImplSCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_call_iface() {
    let _a = p("fixture.rs:5074:8 ctrl_2_call_iface");
    let ctx_s = source_string();
    ctx_call_sccalliface(ctx_s);
}

pub fn ctx_call_sccallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:5080:8 ctx_call_sccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:5083:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5091:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5096:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5103:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5108:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5118:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctrl_2_call_closure() {
    let _a = p("fixture.rs:5139:8 ctrl_2_call_closure");
    let ctx_s = source_string();
    ctx_call_sccallclosure(ctx_s);
}

pub fn ctx_call_scgenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:5145:8 ctx_call_scgenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:5153:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:5158:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:5165:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:5170:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:5180:12 add");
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
}

pub fn ctrl_2_generic_call() {
    let _a = p("fixture.rs:5199:8 ctrl_2_generic_call");
    let ctx_s = source_string();
    ctx_gen_scgenericcall(ctx_s);
}

pub fn ctx_gen_scgenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:5205:8 ctx_gen_scgenericcall");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_scgenericcall_in(ctx_s_in);
}

trait CtxRunnerSCGenericIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCGenericIfaceIn;

impl CtxRunnerSCGenericIfaceIn for CtxImplSCGenericIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:5219:8 CtxImplSCGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5227:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5232:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5239:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5244:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5254:16 add");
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
    }
}

pub fn ctrl_2_generic_iface() {
    let _a = p("fixture.rs:5274:8 ctrl_2_generic_iface");
    let ctx_s = source_string();
    ctx_gen_scgenericiface(ctx_s);
}

pub fn ctx_gen_scgenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:5280:8 ctx_gen_scgenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCGenericIfaceIn = &CtxImplSCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_generic_closure() {
    let _a = p("fixture.rs:5288:8 ctrl_2_generic_closure");
    let ctx_s = source_string();
    ctx_gen_scgenericclosure(ctx_s);
}

pub fn ctx_gen_scgenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:5294:8 ctx_gen_scgenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:5298:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5306:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5311:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5318:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5323:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5333:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_call_scifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:5354:8 ctx_call_scifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:5362:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:5367:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:5374:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:5379:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:5389:12 add");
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
}

trait CtxRunnerSCIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceCall;

impl CtxRunnerSCIfaceCall for CtxImplSCIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:5415:8 CtxImplSCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_scifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_call() {
    let _a = p("fixture.rs:5422:8 ctrl_2_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceCall = &CtxImplSCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:5429:8 ctx_gen_scifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:5438:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:5443:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:5450:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:5455:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:5465:12 add");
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
}

trait CtxRunnerSCIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceGeneric;

impl CtxRunnerSCIfaceGeneric for CtxImplSCIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:5491:8 CtxImplSCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_scifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_generic() {
    let _a = p("fixture.rs:5498:8 ctrl_2_iface_generic");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceGeneric = &CtxImplSCIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerSCIfaceClosure {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceClosure;

impl CtxRunnerSCIfaceClosure for CtxImplSCIfaceClosure {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:5512:8 CtxImplSCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:5515:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:5523:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:5528:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:5535:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:5540:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:5550:20 add");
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
        };
        ctx_cl_in();
    }
}

pub fn ctrl_2_iface_closure() {
    let _a = p("fixture.rs:5572:8 ctrl_2_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceClosure = &CtxImplSCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_scclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:5579:8 ctx_call_scclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:5587:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:5592:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:5599:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:5604:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:5614:12 add");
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
}

pub fn ctrl_2_closure_call() {
    let _a = p("fixture.rs:5633:8 ctrl_2_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:5636:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_scclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_scclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:5644:8 ctx_gen_scclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:5653:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:5658:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:5665:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:5670:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:5680:12 add");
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
}

pub fn ctrl_2_closure_generic() {
    let _a = p("fixture.rs:5699:8 ctrl_2_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:5702:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_scclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerSCClosureIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCClosureIfaceIn;

impl CtxRunnerSCClosureIfaceIn for CtxImplSCClosureIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:5717:8 CtxImplSCClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5725:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5730:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5737:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5742:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5752:16 add");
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
    }
}

pub fn ctrl_2_closure_iface() {
    let _a = p("fixture.rs:5772:8 ctrl_2_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:5775:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCClosureIfaceIn = &CtxImplSCClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSCFieldClosure {
    f: String,
}

pub fn ctrl_2_field_closure() {
    let _a = p("fixture.rs:5788:8 ctrl_2_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:5795:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5803:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5808:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5815:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5820:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5830:16 add");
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
    };
    ctx_cl_in();
}

struct CtxBoxSCClosureFieldIn {
    f: String,
}

pub fn ctrl_2_closure_field() {
    let _a = p("fixture.rs:5855:8 ctrl_2_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:5858:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5870:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5875:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5882:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5887:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5897:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerSCFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCFieldIfaceIn;

impl CtxRunnerSCFieldIfaceIn for CtxImplSCFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:5925:8 CtxImplSCFieldIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:5933:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:5938:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:5945:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:5950:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:5960:16 add");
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
    }
}

struct CtxBoxSCFieldIface {
    f: String,
}

pub fn ctrl_2_field_iface() {
    let _a = p("fixture.rs:5984:8 ctrl_2_field_iface");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldIface { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCFieldIfaceIn = &CtxImplSCFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxSCIfaceFieldIn {
    f: String,
}

trait CtxRunnerSCIfaceField {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceField;

impl CtxRunnerSCIfaceField for CtxImplSCIfaceField {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:6006:8 CtxImplSCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6018:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6023:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6030:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6035:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6045:16 add");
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
    }
}

pub fn ctrl_2_iface_field() {
    let _a = p("fixture.rs:6065:8 ctrl_2_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceField = &CtxImplSCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_screfclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:6072:8 ctx_store_screfclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_closure() {
    let _a = p("fixture.rs:6077:8 ctrl_2_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:6084:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6092:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6097:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6104:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6109:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6119:16 add");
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
    };
    ctx_cl_in();
}

pub fn ctx_store_scclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:6140:8 ctx_store_scclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_2_closure_ref() {
    let _a = p("fixture.rs:6145:8 ctrl_2_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:6148:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6160:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6165:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6172:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6177:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6187:16 add");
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
    };
    ctx_cl();
}

trait CtxRunnerSCRefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCRefIfaceIn;

impl CtxRunnerSCRefIfaceIn for CtxImplSCRefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:6215:8 CtxImplSCRefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6223:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6228:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6235:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6240:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6250:16 add");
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
    }
}

pub fn ctx_store_screfiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:6270:8 ctx_store_screfiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_iface() {
    let _a = p("fixture.rs:6275:8 ctrl_2_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCRefIfaceIn = &CtxImplSCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_scifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:6286:8 ctx_store_scifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSCIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceRef;

impl CtxRunnerSCIfaceRef for CtxImplSCIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:6298:8 CtxImplSCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6310:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6315:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6322:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6327:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6337:16 add");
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
    }
}

pub fn ctrl_2_iface_ref() {
    let _a = p("fixture.rs:6357:8 ctrl_2_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceRef = &CtxImplSCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_2_closure_closure() {
    let _a = p("fixture.rs:6364:8 ctrl_2_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:6367:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:6370:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:6378:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:6383:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:6390:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:6395:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:6405:20 add");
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
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerSCIfaceIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCIfaceIfaceIn;

impl CtxRunnerSCIfaceIfaceIn for CtxImplSCIfaceIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:6435:8 CtxImplSCIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:6443:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:6448:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:6455:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:6460:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:6470:16 add");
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
    }
}

trait CtxRunnerSCIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceIface;

impl CtxRunnerSCIfaceIface for CtxImplSCIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:6497:8 CtxImplSCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCIfaceIfaceIn = &CtxImplSCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_2_iface_iface() {
    let _a = p("fixture.rs:6505:8 ctrl_2_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceIface = &CtxImplSCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scgenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:6512:8 ctx_gen_scgenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:6521:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:6526:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:6533:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:6538:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:6548:12 add");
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
}

pub fn ctrl_2_generic_generic() {
    let _a = p("fixture.rs:6567:8 ctrl_2_generic_generic");
    let ctx_s = source_string();
    ctx_gen_scgenericgeneric(ctx_s);
}

pub fn ctx_gen_scgenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:6573:8 ctx_gen_scgenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_scgenericgeneric_in(ctx_s_in);
}
