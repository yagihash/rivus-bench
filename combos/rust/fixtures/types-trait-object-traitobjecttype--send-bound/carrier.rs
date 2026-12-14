use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:7:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:13:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:21:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:27:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("carrier.rs:35:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:44:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:50:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: 20 };
    let u: i64 = 30;
    let o: Box<dyn FlN<i64> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:68:8 ctx_file_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:72:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:78:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:86:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:92:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("carrier.rs:100:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:109:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:115:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: 10 };
    let cat = FlCat { v: 20 };
    let u: i64 = ctx_src;
    let o: Box<dyn FlN<i64> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:133:8 ctx_file_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:137:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:143:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:151:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:157:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("carrier.rs:165:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:174:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:180:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:198:8 ctx_file_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("carrier.rs:202:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("carrier.rs:208:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("carrier.rs:216:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("carrier.rs:222:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("carrier.rs:230:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:239:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("carrier.rs:245:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}
