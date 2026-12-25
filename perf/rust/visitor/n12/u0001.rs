use crate::bench::{sink, source, sink_string, source_string};
use crate::nodes::*;

#[derive(Default)]
pub struct V5 {
    pub spare: i64,
}

impl Visitor for V5 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(5, r);
        sink(18, self.spare);
        r + source(5)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V5 {
    pub spare: String,
}

impl S_Visitor for S_V5 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(5, &r);
        sink_string(18, &self.spare);
        r + &source_string(5)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct V6 {
    pub spare: i64,
}

impl Visitor for V6 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(6, r);
        sink(19, self.spare);
        source(6)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V6 {
    pub spare: String,
}

impl S_Visitor for S_V6 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(6, &r);
        sink_string(19, &self.spare);
        source_string(6)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct V7 {
    pub spare: i64,
}

impl Visitor for V7 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(7, r);
        sink(20, self.spare);
        r + source(7)
    }
}

#[derive(Default)]
pub struct S_V7 {
    pub spare: String,
}

impl S_Visitor for S_V7 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(7, &r);
        sink_string(20, &self.spare);
        r + &source_string(7)
    }
}

#[derive(Default)]
pub struct V8 {
    pub spare: i64,
}

impl Visitor for V8 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(8, r);
        sink(21, self.spare);
        r + source(8)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V8 {
    pub spare: String,
}

impl S_Visitor for S_V8 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(8, &r);
        sink_string(21, &self.spare);
        r + &source_string(8)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct V9 {
    pub spare: i64,
}

impl Visitor for V9 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(9, r);
        sink(22, self.spare);
        r + source(9)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V9 {
    pub spare: String,
}

impl S_Visitor for S_V9 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(9, &r);
        sink_string(22, &self.spare);
        r + &source_string(9)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}
