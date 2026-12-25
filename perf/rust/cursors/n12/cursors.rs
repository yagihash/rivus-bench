
pub trait Cursor {
    fn advance(&mut self) -> bool;
    fn current(&self) -> i64;
}

pub struct Node1 {
    pub val: i64,
    pub next: Option<Box<Node1>>,
}

pub struct C0 {
    pub data: Vec<i64>,
    pub pos: usize,
}

impl Cursor for C0 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.data.len()
    }

    fn current(&self) -> i64 {
        self.data[self.pos - 1]
    }
}

pub struct C1 {
    pub cur: Option<Box<Node1>>,
    pub rest: Option<Box<Node1>>,
}

impl Cursor for C1 {
    fn advance(&mut self) -> bool {
        let Some(mut node) = self.rest.take() else {
            return false;
        };
        self.rest = node.next.take();
        self.cur = Some(node);
        true
    }

    fn current(&self) -> i64 {
        self.cur.as_ref().unwrap().val
    }
}

pub struct C2 {
    pub first: i64,
    pub second: i64,
    pub state: usize,
}

impl Cursor for C2 {
    fn advance(&mut self) -> bool {
        self.state += 1;
        self.state <= 2
    }

    fn current(&self) -> i64 {
        if self.state == 1 {
            return self.first;
        }
        self.second
    }
}

pub trait S_Cursor {
    fn advance(&mut self) -> bool;
    fn current(&self) -> String;
}

pub struct S_Node1 {
    pub val: String,
    pub next: Option<Box<S_Node1>>,
}

pub struct S_C0 {
    pub data: Vec<String>,
    pub pos: usize,
}

impl S_Cursor for S_C0 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.data.len()
    }

    fn current(&self) -> String {
        self.data[self.pos - 1].clone()
    }
}

pub struct S_C1 {
    pub cur: Option<Box<S_Node1>>,
    pub rest: Option<Box<S_Node1>>,
}

impl S_Cursor for S_C1 {
    fn advance(&mut self) -> bool {
        let Some(mut node) = self.rest.take() else {
            return false;
        };
        self.rest = node.next.take();
        self.cur = Some(node);
        true
    }

    fn current(&self) -> String {
        self.cur.as_ref().unwrap().val.clone()
    }
}

pub struct S_C2 {
    pub first: String,
    pub second: String,
    pub state: usize,
}

impl S_Cursor for S_C2 {
    fn advance(&mut self) -> bool {
        self.state += 1;
        self.state <= 2
    }

    fn current(&self) -> String {
        if self.state == 1 {
            return self.first.clone();
        }
        self.second.clone()
    }
}
