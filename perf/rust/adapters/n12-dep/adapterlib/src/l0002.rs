use super::*;

pub struct Wrap9 {
    pub next: Box<dyn Driver>,
    pub log: Box<dyn Fn(i64)>,
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
    pub seen: i64,
}

impl Driver for Wrap9 {
    fn transact(&mut self, f: &mut dyn FnMut(i64)) {
        self.next.transact(&mut |v| {
            let mut acc = 0;
            acc += self.f1;
            acc += self.f2;
            acc += self.f3;
            self.seen = acc;
            (self.log)(self.f0);
            f(v);
        });
    }
}

pub struct SWrap9 {
    pub next: Box<dyn SDriver>,
    pub log: Box<dyn Fn(String)>,
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
    pub seen: String,
}

impl SDriver for SWrap9 {
    fn transact(&mut self, f: &mut dyn FnMut(String)) {
        self.next.transact(&mut |v| {
            let mut acc = String::new();
            acc += &self.f1;
            acc += &self.f2;
            acc += &self.f3;
            self.seen = acc;
            (self.log)(self.f0.clone());
            f(v);
        });
    }
}

pub struct Wrap10 {
    pub next: Box<dyn Driver>,
    pub f0: i64,
    pub f1: i64,
    pub f2: i64,
    pub f3: i64,
    pub seen: i64,
}

impl Driver for Wrap10 {
    fn transact(&mut self, f: &mut dyn FnMut(i64)) {
        let mut later = Vec::new();
        self.next.transact(&mut |v| {
            let mut acc = 0;
            acc += self.f1;
            acc += self.f2;
            acc += self.f3;
            self.seen = acc;
            later.push(v);
        });
        for v in later {
            f(v);
        }
    }
}

pub struct SWrap10 {
    pub next: Box<dyn SDriver>,
    pub f0: String,
    pub f1: String,
    pub f2: String,
    pub f3: String,
    pub seen: String,
}

impl SDriver for SWrap10 {
    fn transact(&mut self, f: &mut dyn FnMut(String)) {
        let mut later = Vec::new();
        self.next.transact(&mut |v| {
            let mut acc = String::new();
            acc += &self.f1;
            acc += &self.f2;
            acc += &self.f3;
            self.seen = acc;
            later.push(v);
        });
        for v in later {
            f(v);
        }
    }
}
