use std::cell::Cell;
use std::rc::Rc;
use crate::bench::{sink, source, sink_string, source_string};
use crate::observed::*;

pub struct Formula0 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula0 {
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

impl Follower for Formula0 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column0() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula0 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(0, v))));
    step0.item.follow(&watch);
    base.set(source(0));
}

pub struct S_Formula0 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula0 {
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

impl S_Follower for S_Formula0 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column0() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula0 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(0, &v))));
    step0.item.follow(&watch);
    base.set(source_string(0));
}

pub struct Formula1 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula1 {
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

impl Follower for Formula1 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column1() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula1 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(1, v))));
    step0.item.follow(&watch);
    base.set(source(1));
}

pub struct S_Formula1 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula1 {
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

impl S_Follower for S_Formula1 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column1() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula1 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(1, &v))));
    step0.item.follow(&watch);
    base.set(source_string(1));
}

pub struct Formula2 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula2 {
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

impl Follower for Formula2 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column2() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula2 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(2, v))));
    step0.item.follow(&watch);
    base.set(source(2));
}

pub struct S_Formula2 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula2 {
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

impl S_Follower for S_Formula2 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column2() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula2 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(2, &v))));
    step0.item.follow(&watch);
    base.set(source_string(2));
}

pub struct Formula3 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula3 {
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

impl Follower for Formula3 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column3() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula3 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(3, v))));
    step0.item.follow(&watch);
    base.set(source(3));
}

pub struct S_Formula3 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula3 {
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

impl S_Follower for S_Formula3 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column3() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula3 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(3, &v))));
    step0.item.follow(&watch);
    base.set(source_string(3));
}

pub struct Formula4 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula4 {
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

impl Follower for Formula4 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column4() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula4 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(4, v))));
    step0.item.follow(&watch);
    base.set(source(4));
}

pub struct S_Formula4 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula4 {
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

impl S_Follower for S_Formula4 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column4() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula4 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(4, &v))));
    step0.item.follow(&watch);
    base.set(source_string(4));
}
