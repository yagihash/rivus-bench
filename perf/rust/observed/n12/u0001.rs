use std::cell::Cell;
use std::rc::Rc;
use crate::bench::{sink, source, sink_string, source_string};
use crate::observed::*;

pub struct Formula5 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula5 {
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

impl Follower for Formula5 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column5() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula5 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(5, v))));
    step0.item.follow(&watch);
    base.set(source(5));
}

pub struct S_Formula5 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula5 {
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

impl S_Follower for S_Formula5 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column5() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula5 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(5, &v))));
    step0.item.follow(&watch);
    base.set(source_string(5));
}

pub struct Formula6 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula6 {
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

impl Follower for Formula6 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column6() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula6 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(6, v))));
    step0.item.follow(&watch);
    base.set(source(6));
}

pub struct S_Formula6 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula6 {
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

impl S_Follower for S_Formula6 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column6() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula6 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(6, &v))));
    step0.item.follow(&watch);
    base.set(source_string(6));
}

pub struct Formula7 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula7 {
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

impl Follower for Formula7 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column7() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula7 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(7, v))));
    step0.item.follow(&watch);
    base.set(source(7));
}

pub struct S_Formula7 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula7 {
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

impl S_Follower for S_Formula7 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column7() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula7 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(7, &v))));
    step0.item.follow(&watch);
    base.set(source_string(7));
}

pub struct Formula8 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula8 {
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

impl Follower for Formula8 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column8() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula8 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(8, v))));
    step0.item.follow(&watch);
    base.set(source(8));
}

pub struct S_Formula8 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula8 {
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

impl S_Follower for S_Formula8 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column8() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula8 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(8, &v))));
    step0.item.follow(&watch);
    base.set(source_string(8));
}

pub struct Formula9 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula9 {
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

impl Follower for Formula9 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column9() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula9 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(Watch::new(step0.clone(), Box::new(|v| sink(9, v))));
    step0.item.follow(&watch);
    base.set(source(9));
}

pub struct S_Formula9 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula9 {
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

impl S_Follower for S_Formula9 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column9() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula9 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let watch = Rc::new(S_Watch::new(step0.clone(), Box::new(|v| sink_string(9, &v))));
    step0.item.follow(&watch);
    base.set(source_string(9));
}
