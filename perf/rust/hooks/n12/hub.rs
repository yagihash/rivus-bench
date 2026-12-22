use std::any::Any;
use std::cell::RefCell;
use std::rc::Rc;
use crate::bench::{source, source_string};

pub struct Hub {
    fs: RefCell<Vec<Rc<dyn Fn(i64)>>>,
}

impl Hub {
    pub fn add(&self, f: Rc<dyn Fn(i64)>) {
        self.fs.borrow_mut().push(f);
    }

    pub fn fire(&self, i: usize, x: i64) {
        (self.fs.borrow()[i])(x);
    }

    pub fn swap(&self, a: usize, b: usize) {
        self.fs.borrow_mut().swap(a, b);
    }

    pub fn all(&self, x: i64) {
        for f in self.fs.borrow().iter() {
            f(x);
        }
    }
}

pub fn drive() {
    let h = Hub { fs: RefCell::new(Vec::new()) };
    let mut vals: Vec<i64> = vec![0; 12];
    let mut objs: Vec<Rc<dyn Any>> = Vec::with_capacity(12);
    crate::parts::load0(&mut vals);
    crate::parts::build0(&h, &mut objs);
    let x = source(13);
    crate::stir::stir0(&h, x);
    for m in (0..).step_by(2).take_while(|m| 3 * m + 1 < 12) {
        h.swap(3 * m, 3 * m + 1);
    }
    for i in (2..12).step_by(3) {
        h.fire(i, vals[i]);
    }
    h.all(source(12));
    for i in 0..12 {
        if i % 3 != 2 {
            h.fire(i, vals[i]);
        }
    }
    crate::parts::check0(&objs);
}

pub struct S_Hub {
    fs: RefCell<Vec<Rc<dyn Fn(String)>>>,
}

impl S_Hub {
    pub fn add(&self, f: Rc<dyn Fn(String)>) {
        self.fs.borrow_mut().push(f);
    }

    pub fn fire(&self, i: usize, x: String) {
        (self.fs.borrow()[i])(x);
    }

    pub fn swap(&self, a: usize, b: usize) {
        self.fs.borrow_mut().swap(a, b);
    }

    pub fn all(&self, x: String) {
        for f in self.fs.borrow().iter() {
            f(x.clone());
        }
    }
}

pub fn s_drive() {
    let h = S_Hub { fs: RefCell::new(Vec::new()) };
    let mut vals: Vec<String> = vec![String::new(); 12];
    let mut objs: Vec<Rc<dyn Any>> = Vec::with_capacity(12);
    crate::parts::s_load0(&mut vals);
    crate::parts::s_build0(&h, &mut objs);
    let x = source_string(13);
    crate::stir::s_stir0(&h, &x);
    for m in (0..).step_by(2).take_while(|m| 3 * m + 1 < 12) {
        h.swap(3 * m, 3 * m + 1);
    }
    for i in (2..12).step_by(3) {
        h.fire(i, vals[i].clone());
    }
    h.all(source_string(12));
    for i in 0..12 {
        if i % 3 != 2 {
            h.fire(i, vals[i].clone());
        }
    }
    crate::parts::s_check0(&objs);
}
