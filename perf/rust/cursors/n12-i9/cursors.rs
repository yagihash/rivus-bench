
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

pub struct C3 {
    pub ring: Vec<i64>,
    pub head: usize,
    pub step: usize,
}

impl Cursor for C3 {
    fn advance(&mut self) -> bool {
        self.step += 1;
        self.step <= self.ring.len()
    }

    fn current(&self) -> i64 {
        self.ring[(self.head + self.step - 1) % self.ring.len()]
    }
}

pub struct C4 {
    pub rev: Vec<i64>,
    pub pos: usize,
}

impl Cursor for C4 {
    fn advance(&mut self) -> bool {
        if self.pos == 0 {
            return false;
        }
        self.pos -= 1;
        true
    }

    fn current(&self) -> i64 {
        self.rev[self.pos]
    }
}

pub struct C5 {
    pub front: Vec<i64>,
    pub back: Vec<i64>,
    pub cur: i64,
}

impl Cursor for C5 {
    fn advance(&mut self) -> bool {
        if self.front.is_empty() {
            while let Some(v) = self.back.pop() {
                self.front.push(v);
            }
        }
        let Some(v) = self.front.pop() else {
            return false;
        };
        self.cur = v;
        true
    }

    fn current(&self) -> i64 {
        self.cur
    }
}

pub struct C6 {
    pub even: Vec<i64>,
    pub odd: Vec<i64>,
    pub pos: usize,
}

impl Cursor for C6 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.even.len() + self.odd.len()
    }

    fn current(&self) -> i64 {
        let at = self.pos - 1;
        if at % 2 == 0 {
            return self.even[at / 2];
        }
        self.odd[at / 2]
    }
}

pub struct C7 {
    pub data: Vec<i64>,
    pub order: Vec<usize>,
    pub pos: usize,
}

impl Cursor for C7 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.order.len()
    }

    fn current(&self) -> i64 {
        self.data[self.order[self.pos - 1]]
    }
}

pub struct C8 {
    pub chunks: Vec<Vec<i64>>,
    pub chunk: usize,
    pub off: usize,
}

impl Cursor for C8 {
    fn advance(&mut self) -> bool {
        while self.chunk < self.chunks.len() && self.off >= self.chunks[self.chunk].len() {
            self.chunk += 1;
            self.off = 0;
        }
        if self.chunk >= self.chunks.len() {
            return false;
        }
        self.off += 1;
        true
    }

    fn current(&self) -> i64 {
        self.chunks[self.chunk][self.off - 1]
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

pub struct S_C3 {
    pub ring: Vec<String>,
    pub head: usize,
    pub step: usize,
}

impl S_Cursor for S_C3 {
    fn advance(&mut self) -> bool {
        self.step += 1;
        self.step <= self.ring.len()
    }

    fn current(&self) -> String {
        self.ring[(self.head + self.step - 1) % self.ring.len()].clone()
    }
}

pub struct S_C4 {
    pub rev: Vec<String>,
    pub pos: usize,
}

impl S_Cursor for S_C4 {
    fn advance(&mut self) -> bool {
        if self.pos == 0 {
            return false;
        }
        self.pos -= 1;
        true
    }

    fn current(&self) -> String {
        self.rev[self.pos].clone()
    }
}

pub struct S_C5 {
    pub front: Vec<String>,
    pub back: Vec<String>,
    pub cur: String,
}

impl S_Cursor for S_C5 {
    fn advance(&mut self) -> bool {
        if self.front.is_empty() {
            while let Some(v) = self.back.pop() {
                self.front.push(v);
            }
        }
        let Some(v) = self.front.pop() else {
            return false;
        };
        self.cur = v;
        true
    }

    fn current(&self) -> String {
        self.cur.clone()
    }
}

pub struct S_C6 {
    pub even: Vec<String>,
    pub odd: Vec<String>,
    pub pos: usize,
}

impl S_Cursor for S_C6 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.even.len() + self.odd.len()
    }

    fn current(&self) -> String {
        let at = self.pos - 1;
        if at % 2 == 0 {
            return self.even[at / 2].clone();
        }
        self.odd[at / 2].clone()
    }
}

pub struct S_C7 {
    pub data: Vec<String>,
    pub order: Vec<usize>,
    pub pos: usize,
}

impl S_Cursor for S_C7 {
    fn advance(&mut self) -> bool {
        self.pos += 1;
        self.pos <= self.order.len()
    }

    fn current(&self) -> String {
        self.data[self.order[self.pos - 1]].clone()
    }
}

pub struct S_C8 {
    pub chunks: Vec<Vec<String>>,
    pub chunk: usize,
    pub off: usize,
}

impl S_Cursor for S_C8 {
    fn advance(&mut self) -> bool {
        while self.chunk < self.chunks.len() && self.off >= self.chunks[self.chunk].len() {
            self.chunk += 1;
            self.off = 0;
        }
        if self.chunk >= self.chunks.len() {
            return false;
        }
        self.off += 1;
        true
    }

    fn current(&self) -> String {
        self.chunks[self.chunk][self.off - 1].clone()
    }
}
