use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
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
    o
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:67:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ecallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn flow_left_call_generic() {
    let _a = p("fixture.rs:74:8 flow_left_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallgeneric(ctx_s);
    sink(ctx_r);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:88:8 CtxImplECallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:96:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:101:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:108:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:113:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:123:16 add");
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
        o
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:143:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_left_call_iface() {
    let _a = p("fixture.rs:151:8 flow_left_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ecalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:158:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:161:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:169:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:174:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:181:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:186:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:196:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn flow_left_call_closure() {
    let _a = p("fixture.rs:218:8 flow_left_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:225:8 ctx_call_egenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:233:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:238:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:245:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:250:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:260:12 add");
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
    o
}

pub fn flow_left_generic_call() {
    let _a = p("fixture.rs:279:8 flow_left_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:286:8 ctx_gen_egenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_call_egenericcall_in(ctx_s_in);
    ctx_r_in
}

trait CtxRunnerEGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEGenericIfaceIn;

impl CtxRunnerEGenericIfaceIn for CtxImplEGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:301:8 CtxImplEGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:309:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:314:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:321:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:326:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:336:16 add");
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
        o
    }
}

pub fn flow_left_generic_iface() {
    let _a = p("fixture.rs:356:8 flow_left_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:363:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_left_generic_closure() {
    let _a = p("fixture.rs:372:8 flow_left_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:379:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:383:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:391:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:396:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:403:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:408:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:418:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:440:8 ctx_call_eifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:448:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:453:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:460:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:465:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:475:12 add");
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
    o
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:501:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_left_iface_call() {
    let _a = p("fixture.rs:509:8 flow_left_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:517:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:526:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:531:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:538:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:543:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:553:12 add");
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
    o
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:579:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_left_iface_generic() {
    let _a = p("fixture.rs:587:8 flow_left_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceGeneric = &CtxImplEIfaceGeneric;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

trait CtxRunnerEIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceClosure;

impl CtxRunnerEIfaceClosure for CtxImplEIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:602:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:605:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:613:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:618:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:625:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:630:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:640:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn flow_left_iface_closure() {
    let _a = p("fixture.rs:663:8 flow_left_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:671:8 ctx_call_eclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:679:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:684:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:691:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:696:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:706:12 add");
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
    o
}

pub fn flow_left_closure_call() {
    let _a = p("fixture.rs:725:8 flow_left_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:728:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:738:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:747:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:752:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:759:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:764:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:774:12 add");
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
    o
}

pub fn flow_left_closure_generic() {
    let _a = p("fixture.rs:793:8 flow_left_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:796:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eclosuregeneric_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEClosureIfaceIn;

impl CtxRunnerEClosureIfaceIn for CtxImplEClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:813:8 CtxImplEClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:821:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:826:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:833:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:838:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:848:16 add");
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
        o
    }
}

pub fn flow_left_closure_iface() {
    let _a = p("fixture.rs:868:8 flow_left_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:871:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

struct CtxBoxEFieldClosure {
    f: i64,
}

impl CtxBoxEFieldClosure {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:887:8 CtxBoxEFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:890:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:898:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:903:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:910:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:915:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:925:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn flow_left_field_closure() {
    let _a = p("fixture.rs:948:8 flow_left_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

impl CtxBoxEClosureFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:962:8 CtxBoxEClosureFieldIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:970:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:975:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:982:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:987:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:997:16 add");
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
        self.f = o;
    }
}

pub fn flow_left_closure_field() {
    let _a = p("fixture.rs:1017:8 flow_left_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1020:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEFieldIfaceIn;

impl CtxRunnerEFieldIfaceIn for CtxImplEFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1039:8 CtxImplEFieldIfaceIn::run");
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
        o
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

impl CtxBoxEFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1099:8 CtxBoxEFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn flow_left_field_iface() {
    let _a = p("fixture.rs:1108:8 flow_left_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldIface { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxEIfaceFieldIn {
    f: i64,
}

impl CtxBoxEIfaceFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:1122:8 CtxBoxEIfaceFieldIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1130:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1135:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1142:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1147:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1157:16 add");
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
        self.f = o;
    }
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1184:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn flow_left_iface_field() {
    let _a = p("fixture.rs:1194:8 flow_left_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_erefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1202:8 ctx_out_erefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1205:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1213:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1218:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1225:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1230:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1240:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn flow_left_ref_closure() {
    let _a = p("fixture.rs:1262:8 flow_left_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1271:8 ctx_out_eclosureref_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1279:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1284:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1291:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1296:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1306:12 add");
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
    *ctx_o_in = o;
}

pub fn flow_left_closure_ref() {
    let _a = p("fixture.rs:1325:8 flow_left_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1328:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eclosureref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerERefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplERefIfaceIn;

impl CtxRunnerERefIfaceIn for CtxImplERefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1347:8 CtxImplERefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1355:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1360:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1367:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1372:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1382:16 add");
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
        o
    }
}

pub fn ctx_out_erefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1402:8 ctx_out_erefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn flow_left_ref_iface() {
    let _a = p("fixture.rs:1410:8 flow_left_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1419:8 ctx_out_eifaceref_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1427:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1432:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1439:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1444:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1454:12 add");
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
    *ctx_o_in = o;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1480:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn flow_left_iface_ref() {
    let _a = p("fixture.rs:1490:8 flow_left_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn flow_left_closure_closure() {
    let _a = p("fixture.rs:1498:8 flow_left_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1501:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1504:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:1512:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:1517:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:1524:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:1529:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:1539:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEIfaceIfaceIn;

impl CtxRunnerEIfaceIfaceIn for CtxImplEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1571:8 CtxImplEIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1579:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1584:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1591:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1596:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1606:16 add");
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
        o
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1633:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn flow_left_iface_iface() {
    let _a = p("fixture.rs:1642:8 flow_left_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1650:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1659:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1664:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1671:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1676:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1686:12 add");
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
    o
}

pub fn flow_left_generic_generic() {
    let _a = p("fixture.rs:1705:8 flow_left_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1712:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_egenericgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1720:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1729:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1734:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1741:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1746:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1756:12 add");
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
    o
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:1775:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ccallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:1782:8 ctrl_1_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallgeneric(ctx_s);
    sink(ctx_r);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1796:8 CtxImplCCallIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1804:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1809:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1816:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1821:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1831:16 add");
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
        o
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:1851:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:1859:8 ctrl_1_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ccalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:1866:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1869:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:1877:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1882:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:1889:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:1894:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:1904:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:1926:8 ctrl_1_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:1933:8 ctx_call_cgenericcall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:1941:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1946:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:1953:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:1958:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:1968:12 add");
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
    o
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:1987:8 ctrl_1_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1994:8 ctx_gen_cgenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_call_cgenericcall_in(ctx_s_in);
    ctx_r_in
}

trait CtxRunnerCGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCGenericIfaceIn;

impl CtxRunnerCGenericIfaceIn for CtxImplCGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:2009:8 CtxImplCGenericIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2017:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2022:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2029:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2034:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2044:16 add");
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
        o
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:2064:8 ctrl_1_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:2071:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:2080:8 ctrl_1_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:2087:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:2091:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2099:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2104:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2111:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2116:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2126:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:2148:8 ctx_call_cifacecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2156:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2161:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2168:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2173:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2183:12 add");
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
    o
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:2209:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:2217:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:2225:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2234:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2239:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2246:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2251:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2261:12 add");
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
    o
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:2287:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:2295:8 ctrl_1_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceGeneric = &CtxImplCIfaceGeneric;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

trait CtxRunnerCIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceClosure;

impl CtxRunnerCIfaceClosure for CtxImplCIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:2310:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:2313:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:2321:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:2326:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:2333:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:2338:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:2348:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:2371:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:2379:8 ctx_call_cclosurecall_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2387:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2392:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2399:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2404:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2414:12 add");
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
    o
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:2433:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:2436:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:2446:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2455:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2460:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2467:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:2472:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:2482:12 add");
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
    o
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:2501:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:2504:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cclosuregeneric_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCClosureIfaceIn;

impl CtxRunnerCClosureIfaceIn for CtxImplCClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:2521:8 CtxImplCClosureIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2529:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2534:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2541:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2546:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2556:16 add");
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
        o
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:2576:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:2579:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCClosureIfaceIn = &CtxImplCClosureIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

struct CtxBoxCFieldClosure {
    f: i64,
}

impl CtxBoxCFieldClosure {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:2595:8 CtxBoxCFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:2598:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:2606:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:2611:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:2618:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:2623:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:2633:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:2656:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

impl CtxBoxCClosureFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:2670:8 CtxBoxCClosureFieldIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2678:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2683:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2690:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2695:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2705:16 add");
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
        self.f = o;
    }
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:2725:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:2728:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCFieldIfaceIn;

impl CtxRunnerCFieldIfaceIn for CtxImplCFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:2747:8 CtxImplCFieldIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2755:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2760:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2767:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2772:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2782:16 add");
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
        o
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

impl CtxBoxCFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:2807:8 CtxBoxCFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:2816:8 ctrl_1_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldIface { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxCIfaceFieldIn {
    f: i64,
}

impl CtxBoxCIfaceFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:2830:8 CtxBoxCIfaceFieldIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2838:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2843:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2850:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2855:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2865:16 add");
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
        self.f = o;
    }
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:2892:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:2902:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_crefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:2910:8 ctx_out_crefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:2913:21 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:2921:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2926:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:2933:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:2938:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:2948:16 add");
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
        o
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:2970:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:2979:8 ctx_out_cclosureref_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:2987:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:2992:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:2999:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3004:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3014:12 add");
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
    *ctx_o_in = o;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:3033:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:3036:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cclosureref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCRefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCRefIfaceIn;

impl CtxRunnerCRefIfaceIn for CtxImplCRefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:3055:8 CtxImplCRefIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3063:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3068:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3075:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3080:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3090:16 add");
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
        o
    }
}

pub fn ctx_out_crefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:3110:8 ctx_out_crefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:3118:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:3127:8 ctx_out_cifaceref_in");
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3135:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3140:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3147:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3152:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3162:12 add");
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
    *ctx_o_in = o;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:3188:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:3198:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:3206:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:3209:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:3212:25 closure");
            trait OvJ: Sized {
                fn plus(self, o: &Self) -> Self;
                fn join(self, o: Self) -> Self;
            }
            
            impl OvJ for i64 {
                fn plus(self, o: &i64) -> i64 {
                    let _a = p("fixture.rs:3220:20 plus");
                    self + o
                }
            
                fn join(self, o: i64) -> i64 {
                    let _a = p("fixture.rs:3225:20 join");
                    self ^ o
                }
            }
            
            impl OvJ for String {
                fn plus(self, o: &String) -> String {
                    let _a = p("fixture.rs:3232:20 plus");
                    self + o
                }
            
                fn join(self, o: String) -> String {
                    let _a = p("fixture.rs:3237:20 join");
                    self + &o
                }
            }
            
            struct OvW<T>(T);
            
            impl<T: OvJ> std::ops::Add for OvW<T> {
                type Output = OvW<T>;
                fn add(self, o: OvW<T>) -> OvW<T> {
                    let _a = p("fixture.rs:3247:20 add");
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
            o
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCIfaceIfaceIn;

impl CtxRunnerCIfaceIfaceIn for CtxImplCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:3279:8 CtxImplCIfaceIfaceIn::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:3287:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:3292:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:3299:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:3304:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:3314:16 add");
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
        o
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:3341:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:3350:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:3358:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    trait OvJ: Sized {
        fn plus(self, o: &Self) -> Self;
        fn join(self, o: Self) -> Self;
    }
    
    impl OvJ for i64 {
        fn plus(self, o: &i64) -> i64 {
            let _a = p("fixture.rs:3367:12 plus");
            self + o
        }
    
        fn join(self, o: i64) -> i64 {
            let _a = p("fixture.rs:3372:12 join");
            self ^ o
        }
    }
    
    impl OvJ for String {
        fn plus(self, o: &String) -> String {
            let _a = p("fixture.rs:3379:12 plus");
            self + o
        }
    
        fn join(self, o: String) -> String {
            let _a = p("fixture.rs:3384:12 join");
            self + &o
        }
    }
    
    struct OvW<T>(T);
    
    impl<T: OvJ> std::ops::Add for OvW<T> {
        type Output = OvW<T>;
        fn add(self, o: OvW<T>) -> OvW<T> {
            let _a = p("fixture.rs:3394:12 add");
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
    o
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:3413:8 ctrl_1_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:3420:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_cgenericgeneric_in(ctx_s_in);
    ctx_r_in
}
