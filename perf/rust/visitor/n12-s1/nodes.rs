
pub trait Node {
    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64;
}

pub trait Visitor: std::any::Any {
    fn visit0(&self, n: &N0, x: i64, t: i64) -> i64;
    fn visit1(&self, n: &N1, x: i64, t: i64) -> i64;
    fn visit2(&self, n: &N2, x: i64, t: i64) -> i64;
    fn visit3(&self, n: &N3, x: i64, t: i64) -> i64;
}

pub struct N0 {
    pub child: Box<dyn Node>,
}

impl Node for N0 {

    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64 {
        v.visit0(self, x, t)
    }
}

pub struct N1 {
    pub child: Box<dyn Node>,
}

impl Node for N1 {

    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64 {
        v.visit1(self, x, t)
    }
}

pub struct N2 {
    pub child: Box<dyn Node>,
}

impl Node for N2 {

    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64 {
        v.visit2(self, x, t)
    }
}

pub struct N3 {
    pub child: Box<dyn Node>,
}

impl Node for N3 {

    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64 {
        v.visit3(self, x, t)
    }
}

pub struct Leaf;

impl Node for Leaf {

    fn accept(&self, v: &dyn Visitor, x: i64, t: i64) -> i64 {
        x
    }
}

pub trait S_Node {
    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String;
}

pub trait S_Visitor: std::any::Any {
    fn visit0(&self, n: &S_N0, x: String, t: i64) -> String;
    fn visit1(&self, n: &S_N1, x: String, t: i64) -> String;
    fn visit2(&self, n: &S_N2, x: String, t: i64) -> String;
    fn visit3(&self, n: &S_N3, x: String, t: i64) -> String;
}

pub struct S_N0 {
    pub child: Box<dyn S_Node>,
}

impl S_Node for S_N0 {

    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String {
        v.visit0(self, x, t)
    }
}

pub struct S_N1 {
    pub child: Box<dyn S_Node>,
}

impl S_Node for S_N1 {

    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String {
        v.visit1(self, x, t)
    }
}

pub struct S_N2 {
    pub child: Box<dyn S_Node>,
}

impl S_Node for S_N2 {

    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String {
        v.visit2(self, x, t)
    }
}

pub struct S_N3 {
    pub child: Box<dyn S_Node>,
}

impl S_Node for S_N3 {

    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String {
        v.visit3(self, x, t)
    }
}

pub struct S_Leaf;

impl S_Node for S_Leaf {

    fn accept(&self, v: &dyn S_Visitor, x: String, t: i64) -> String {
        x
    }
}
