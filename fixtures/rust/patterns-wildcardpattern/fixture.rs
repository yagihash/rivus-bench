use crate::rt::{d, p, t};

// A type with a Drop of the fixture: the call of its drop shows when a value goes out of scope, and so whether a pattern moved it.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:9:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    // `_` binds nothing, so it does not move the payload: it stays in `s` until the end of fixture.
    match s {
        Some(_) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(4);
    // `let _ =` binds nothing either: the temporary is dropped at the end of its statement, while `let _x =` keeps the value
    // until the end of the scope.
    let _ = Noisy { n: 2 };
    t(5);
    let _x = Noisy { n: 3 };
    t(9);
}
