use crate::rt::{d, p, t};

const LIMIT: i32 = 3;

enum Shape {
    Circle,
    Square,
}

impl Shape {
    const SIDES: u8 = 4;
}

// A path names a unit variant or a constant; the arm is taken when the value equals it.
pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut s = Shape::Circle;
    if d() {
        s = Shape::Square;
    }
    match s {
        Shape::Circle => {
            t(2);
        }
        Shape::Square => {
            t(3);
        }
    }
    let mut n = 0;
    if d() {
        n = LIMIT;
    }
    match n {
        LIMIT => {
            t(4);
        }
        _ => {
            t(5);
        }
    }
    // An associated constant is a path as well.
    let mut sides = 3;
    if d() {
        sides = 4;
    }
    match sides {
        Shape::SIDES => {
            t(6);
        }
        _ => {
            t(7);
        }
    }
    t(9);
}
