pub struct Node {
    pub kids: Vec<Box<Node>>,
    pub s: i64,
    pub l: Vec<i64>,
}

impl Node {
    pub fn put(mut self: &mut Self, a: i64, b: i64, steps: usize) {
        for _ in 0..steps {
            self.s = a;
            self.l.push(b);
            if self.kids.is_empty() {
                return;
            }
            self = &mut self.kids[0];
        }
    }
}

pub fn build(nodes: usize) -> Box<Node> {
    let mut root = Box::new(Node { kids: Vec::new(), s: 0, l: Vec::new() });
    let mut n: &mut Node = &mut root;
    for _ in 0..nodes {
        n.kids = vec![Box::new(Node { kids: Vec::new(), s: 0, l: Vec::new() }), Box::new(Node { kids: Vec::new(), s: 0, l: Vec::new() })];
        n = &mut n.kids[0];
    }
    root
}

pub struct NodeS {
    pub kids: Vec<Box<NodeS>>,
    pub s: String,
    pub l: Vec<String>,
}

impl NodeS {
    pub fn put(mut self: &mut Self, a: String, b: String, steps: usize) {
        for _ in 0..steps {
            self.s = a.clone();
            self.l.push(b.clone());
            if self.kids.is_empty() {
                return;
            }
            self = &mut self.kids[0];
        }
    }
}

pub fn s_build(nodes: usize) -> Box<NodeS> {
    let mut root = Box::new(NodeS { kids: Vec::new(), s: String::new(), l: Vec::new() });
    let mut n: &mut NodeS = &mut root;
    for _ in 0..nodes {
        n.kids = vec![Box::new(NodeS { kids: Vec::new(), s: String::new(), l: Vec::new() }), Box::new(NodeS { kids: Vec::new(), s: String::new(), l: Vec::new() })];
        n = &mut n.kids[0];
    }
    root
}
