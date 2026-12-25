use std::cell::RefCell;
use std::rc::Weak;
use crate::bench::{sink, source, sink_string, source_string};
use crate::nodes::*;

#[derive(Default)]
pub struct V0 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V0 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 0 {
            return r;
        }
        sink(0, r);
        sink(13, self.spare);
        r + source(0)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct S_V0 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V0 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 0 {
            return r;
        }
        sink_string(0, &r);
        sink_string(13, &self.spare);
        r + &source_string(0)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct V1 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V1 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 1 {
            return r;
        }
        sink(1, r);
        sink(14, self.spare);
        source(1)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct S_V1 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V1 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 1 {
            return r;
        }
        sink_string(1, &r);
        sink_string(14, &self.spare);
        source_string(1)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct V2 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V2 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 2 {
            return r;
        }
        sink(2, r);
        sink(15, self.spare);
        r + source(2)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct S_V2 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V2 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 2 {
            return r;
        }
        sink_string(2, &r);
        sink_string(15, &self.spare);
        r + &source_string(2)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct V3 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V3 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 3 {
            return r;
        }
        sink(3, r);
        sink(16, self.spare);
        r + source(3)
    }
}

#[derive(Default)]
pub struct S_V3 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V3 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 3 {
            return r;
        }
        sink_string(3, &r);
        sink_string(16, &self.spare);
        r + &source_string(3)
    }
}

#[derive(Default)]
pub struct V4 {
    pub spare: i64,
    pub next: RefCell<Option<Weak<dyn Visitor>>>,
}

impl Visitor for V4 {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 4 {
            return r;
        }
        sink(4, r);
        sink(17, self.spare);
        r + source(4)
    }

    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64 {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}

#[derive(Default)]
pub struct S_V4 {
    pub spare: String,
    pub next: RefCell<Option<Weak<dyn S_Visitor>>>,
}

impl S_Visitor for S_V4 {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        let r = n.child.accept(next.as_ref(), x, t);
        if t != 4 {
            return r;
        }
        sink_string(4, &r);
        sink_string(17, &self.spare);
        r + &source_string(4)
    }

    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }

    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String {
        let next = self.next.borrow().as_ref().and_then(Weak::upgrade).unwrap();
        n.child.accept(next.as_ref(), x, t)
    }
}
