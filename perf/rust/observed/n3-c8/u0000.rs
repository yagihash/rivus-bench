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

pub fn column0() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula0 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(Formula1 { item: Item::new(0), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(Formula2 { item: Item::new(0), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(Formula3 { item: Item::new(0), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(Formula4 { item: Item::new(0), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(Formula5 { item: Item::new(0), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(Formula6 { item: Item::new(0), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(Formula7 { item: Item::new(0), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(Watch::new(step7.clone(), Box::new(|v| sink(0, v))));
    step7.item.follow(&watch);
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

pub fn s_column0() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula0 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(S_Formula1 { item: S_Item::new(String::new()), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(S_Formula2 { item: S_Item::new(String::new()), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(S_Formula3 { item: S_Item::new(String::new()), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(S_Formula4 { item: S_Item::new(String::new()), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(S_Formula5 { item: S_Item::new(String::new()), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(S_Formula6 { item: S_Item::new(String::new()), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(S_Formula7 { item: S_Item::new(String::new()), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(S_Watch::new(step7.clone(), Box::new(|v| sink_string(0, &v))));
    step7.item.follow(&watch);
    base.set(source_string(0));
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

pub struct Formula12 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula12 {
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

impl Follower for Formula12 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula13 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula13 {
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

impl Follower for Formula13 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula14 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula14 {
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

impl Follower for Formula14 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula15 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula15 {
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

impl Follower for Formula15 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column1() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula8 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(Formula9 { item: Item::new(0), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(Formula10 { item: Item::new(0), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(Formula11 { item: Item::new(0), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(Formula12 { item: Item::new(0), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(Formula13 { item: Item::new(0), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(Formula14 { item: Item::new(0), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(Formula15 { item: Item::new(0), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(Watch::new(step7.clone(), Box::new(|v| sink(1, v))));
    step7.item.follow(&watch);
    base.set(source(1));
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

pub struct S_Formula12 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula12 {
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

impl S_Follower for S_Formula12 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula13 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula13 {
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

impl S_Follower for S_Formula13 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula14 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula14 {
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

impl S_Follower for S_Formula14 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula15 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula15 {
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

impl S_Follower for S_Formula15 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column1() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula8 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(S_Formula9 { item: S_Item::new(String::new()), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(S_Formula10 { item: S_Item::new(String::new()), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(S_Formula11 { item: S_Item::new(String::new()), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(S_Formula12 { item: S_Item::new(String::new()), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(S_Formula13 { item: S_Item::new(String::new()), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(S_Formula14 { item: S_Item::new(String::new()), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(S_Formula15 { item: S_Item::new(String::new()), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(S_Watch::new(step7.clone(), Box::new(|v| sink_string(1, &v))));
    step7.item.follow(&watch);
    base.set(source_string(1));
}

pub struct Formula16 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula16 {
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

impl Follower for Formula16 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula17 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula17 {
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

impl Follower for Formula17 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula18 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula18 {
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

impl Follower for Formula18 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula19 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula19 {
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

impl Follower for Formula19 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula20 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula20 {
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

impl Follower for Formula20 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula21 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula21 {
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

impl Follower for Formula21 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula22 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula22 {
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

impl Follower for Formula22 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct Formula23 {
    item: Item,
    left: Rc<dyn Observable>,
    ready: Cell<bool>,
}

impl Observable for Formula23 {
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

impl Follower for Formula23 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn column2() {
    let base = Rc::new(Item::new(0));
    let step0 = Rc::new(Formula16 { item: Item::new(0), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(Formula17 { item: Item::new(0), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(Formula18 { item: Item::new(0), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(Formula19 { item: Item::new(0), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(Formula20 { item: Item::new(0), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(Formula21 { item: Item::new(0), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(Formula22 { item: Item::new(0), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(Formula23 { item: Item::new(0), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(Watch::new(step7.clone(), Box::new(|v| sink(2, v))));
    step7.item.follow(&watch);
    base.set(source(2));
}

pub struct S_Formula16 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula16 {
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

impl S_Follower for S_Formula16 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula17 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula17 {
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

impl S_Follower for S_Formula17 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula18 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula18 {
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

impl S_Follower for S_Formula18 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula19 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula19 {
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

impl S_Follower for S_Formula19 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula20 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula20 {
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

impl S_Follower for S_Formula20 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula21 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula21 {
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

impl S_Follower for S_Formula21 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula22 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula22 {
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

impl S_Follower for S_Formula22 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub struct S_Formula23 {
    item: S_Item,
    left: Rc<dyn S_Observable>,
    ready: Cell<bool>,
}

impl S_Observable for S_Formula23 {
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

impl S_Follower for S_Formula23 {
    fn refresh(&self) {
        self.set(self.left.value());
    }
}

pub fn s_column2() {
    let base = Rc::new(S_Item::new(String::new()));
    let step0 = Rc::new(S_Formula16 { item: S_Item::new(String::new()), left: base.clone(), ready: Cell::new(false) });
    base.follow(&step0);
    let step1 = Rc::new(S_Formula17 { item: S_Item::new(String::new()), left: step0.clone(), ready: Cell::new(false) });
    step0.item.follow(&step1);
    let step2 = Rc::new(S_Formula18 { item: S_Item::new(String::new()), left: step1.clone(), ready: Cell::new(false) });
    step1.item.follow(&step2);
    let step3 = Rc::new(S_Formula19 { item: S_Item::new(String::new()), left: step2.clone(), ready: Cell::new(false) });
    step2.item.follow(&step3);
    let step4 = Rc::new(S_Formula20 { item: S_Item::new(String::new()), left: step3.clone(), ready: Cell::new(false) });
    step3.item.follow(&step4);
    let step5 = Rc::new(S_Formula21 { item: S_Item::new(String::new()), left: step4.clone(), ready: Cell::new(false) });
    step4.item.follow(&step5);
    let step6 = Rc::new(S_Formula22 { item: S_Item::new(String::new()), left: step5.clone(), ready: Cell::new(false) });
    step5.item.follow(&step6);
    let step7 = Rc::new(S_Formula23 { item: S_Item::new(String::new()), left: step6.clone(), ready: Cell::new(false) });
    step6.item.follow(&step7);
    let watch = Rc::new(S_Watch::new(step7.clone(), Box::new(|v| sink_string(2, &v))));
    step7.item.follow(&watch);
    base.set(source_string(2));
}
