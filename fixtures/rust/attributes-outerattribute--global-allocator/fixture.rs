use crate::rt::{d, p, t};

// `#[global_allocator]` makes a static the allocator of the whole program: std calls its `alloc` and `dealloc` for every allocation, the runtime's and
// the harness's included. The static is `Gate(Counting)`: `rt::Gate` forwards to `Counting` only between `arm(true)` and `arm(false)` (and never from inside
// it), so the truth has the two calls that the one `Box` of the region makes and none that the runtime makes. Both are made by std, from the fixture.
// The gate is armed for the calling thread only: a fixture must not allocate from another thread while armed.
use std::alloc::{GlobalAlloc, Layout, System};
use crate::rt::{arm, Gate};

struct Counting;

unsafe impl GlobalAlloc for Counting {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        let _a = p("fixture.rs:13:15 alloc");
        t(2);
        unsafe { System.alloc(l) }
    }
    unsafe fn dealloc(&self, ptr: *mut u8, l: Layout) {
        let _a = p("fixture.rs:18:15 dealloc");
        t(3);
        unsafe { System.dealloc(ptr, l) }
    }
}

#[global_allocator]
static ALLOC: Gate<Counting> = Gate(Counting);

pub fn fixture() {
    let _a = p("fixture.rs:28:8 fixture");
    t(1);
    arm(true);
    let b = Box::new(1);
    drop(b);
    arm(false);
    if d() {
        t(5);
    }
    t(9);
}
