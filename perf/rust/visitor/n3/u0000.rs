use crate::bench::{sink, source, sink_string, source_string};
use crate::nodes::*;

#[derive(Default)]
pub struct V0 {
    pub spare: i64,
}

impl Visitor for V0 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(0, r);
        sink(4, self.spare);
        r + source(0)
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
pub struct S_V0 {
    pub spare: String,
}

impl S_Visitor for S_V0 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(0, &r);
        sink_string(4, &self.spare);
        r + &source_string(0)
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
pub struct V1 {
    pub spare: i64,
}

impl Visitor for V1 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(1, r);
        sink(5, self.spare);
        source(1)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V1 {
    pub spare: String,
}

impl S_Visitor for S_V1 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(1, &r);
        sink_string(5, &self.spare);
        source_string(1)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct V2 {
    pub spare: i64,
}

impl Visitor for V2 {
    fn visit0(&self, n: &N0, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &N1, x: i64) -> i64 {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &N2, x: i64) -> i64 {
        let r = n.child.accept(self, x);
        sink(2, r);
        sink(6, self.spare);
        r + source(2)
    }

    fn visit3(&self, n: &N3, x: i64) -> i64 {
        n.child.accept(self, x)
    }
}

#[derive(Default)]
pub struct S_V2 {
    pub spare: String,
}

impl S_Visitor for S_V2 {
    fn visit0(&self, n: &S_N0, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit1(&self, n: &S_N1, x: String) -> String {
        n.child.accept(self, x)
    }

    fn visit2(&self, n: &S_N2, x: String) -> String {
        let r = n.child.accept(self, x);
        sink_string(2, &r);
        sink_string(6, &self.spare);
        r + &source_string(2)
    }

    fn visit3(&self, n: &S_N3, x: String) -> String {
        n.child.accept(self, x)
    }
}
