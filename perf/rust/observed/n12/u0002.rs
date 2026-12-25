use std::cell::Cell;
use std::rc::Rc;
use crate::bench::{sink, source, sink_string, source_string};
use crate::observed::*;

pub struct Formula10 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula10 {
    fn item(&self) -> &Item {
        &self.item
    }

    fn value(&self) -> i64 {
        if !self.ready.get() {
            self.ready.set(true);
            self.set(self.left.value());
        }
        self.item.held.get()
    }
}

impl Follower for Formula10 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column10() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula10 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(10, v))));
    step0.item.follow(&watch);
    base.set(source(10));
}

pub struct S_Formula10 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula10 {
    fn item(&self) -> &S_Item {
        &self.item
    }

    fn value(&self) -> String {
        if !self.ready.get() {
            self.ready.set(true);
            self.set(self.left.value());
        }
        self.item.held.borrow().clone()
    }
}

impl S_Follower for S_Formula10 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column10() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula10 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(10, &v))));
    step0.item.follow(&watch);
    base.set(source_string(10));
}

pub struct Formula11 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula11 {
    fn item(&self) -> &Item {
        &self.item
    }

    fn value(&self) -> i64 {
        if !self.ready.get() {
            self.ready.set(true);
            self.set(self.left.value());
        }
        self.item.held.get()
    }
}

impl Follower for Formula11 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column11() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula11 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(11, v))));
    step0.item.follow(&watch);
    base.set(source(11));
}

pub struct S_Formula11 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula11 {
    fn item(&self) -> &S_Item {
        &self.item
    }

    fn value(&self) -> String {
        if !self.ready.get() {
            self.ready.set(true);
            self.set(self.left.value());
        }
        self.item.held.borrow().clone()
    }
}

impl S_Follower for S_Formula11 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column11() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula11 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(11, &v))));
    step0.item.follow(&watch);
    base.set(source_string(11));
}
