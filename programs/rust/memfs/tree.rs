// tree: the directories of memfs: a directory keeps its entries in the order they were added, finds one by its name, and lists them. The
// listing and the export of the first entry are written to an out.
use crate::model::{Meta, MetaRef, Out};
use crate::node::{Node, NodeRef};
use std::rc::Rc;

/// Visit is what a walk calls for each entry.
pub type Visit = Rc<dyn Fn(&Entry)>;

/// MAX_FILL is the number of entries that a fill reaches.
const MAX_FILL: usize = 64;

/// Entry is a name in a directory and the node that it names. Two entries may name one node (a hard link).
pub struct Entry {
    pub name: String,
    pub node: NodeRef,
}

/// new_entry makes an entry.
pub fn new_entry(name: &str, n: NodeRef) -> Entry {
    
    Entry { name: name.to_string(), node: n }
}

/// Dir is a directory; it is a node too.
pub struct Dir {
    name: String,
    ents: Vec<Entry>,
    meta: MetaRef,
}

impl Dir {
    pub fn new(name: &str) -> Dir {
        
        Dir { name: name.to_string(), ents: Vec::new(), meta: Meta::new("root", "wheel", "0755").shared() }
    }

    /// add puts a node into the directory under a name.
    pub fn add(&mut self, name: &str, n: NodeRef) {
        
        self.ents.push(new_entry(name, n));
    }

    /// link makes a second name for the node that the name existing holds: a hard link.
    pub fn link(&mut self, name: &str, existing: &str) {
        
        let n = self.open(existing);
        self.add(name, n.unwrap());
    }

    /// open is the node that the first entry with the name holds, and None when there is none.
    pub fn open(&self, name: &str) -> Option<NodeRef> {
        
        for e in &self.ents {
            if e.name == name {
                return Some(Rc::clone(&e.node));
            }
        }
        None
    }

    /// entries are the entries in the order they were added.
    pub fn entries(&self) -> &[Entry] {
        
        &self.ents
    }

    /// entries_mut are the entries, which a rename may change.
    pub fn entries_mut(&mut self) -> &mut [Entry] {
        
        &mut self.ents
    }

    /// fill writes the text into every node of the directory, through each entry (at most MAX_FILL of them).
    pub fn fill(&mut self, text: &str) {
        
        for (i, e) in self.ents.iter_mut().enumerate() {
            if i < MAX_FILL {
                e.node.write(text);
            }
        }
    }
}

impl Node for Dir {
    fn name(&self) -> String {
        
        self.name.clone()
    }

    fn read(&self) -> String {
        
        let mut text = String::new();
        for e in &self.ents {
            text.push_str(&e.name);
            text.push(',');
        }
        text
    }

    fn write(&self, _s: &str) {
        
    }

    fn meta(&self) -> MetaRef {
        
        Rc::clone(&self.meta)
    }
}

/// join is the path of a name in a directory.
pub fn join(dir: &str, name: &str) -> String {
    
    dir.to_string() + "/" + name
}

/// Line is a row of a listing: its position, the name of an entry and its owner.
pub struct Line {
    pub pos: usize,
    pub name: String,
    pub owner: String,
}

/// rows turns the entries into the rows of a listing.
pub fn rows(es: &[Entry]) -> Vec<Line> {
    
    let mut ls = Vec::new();
    for (i, e) in es.iter().enumerate() {
        ls.push(Line { pos: i, name: e.name.clone(), owner: e.node.meta().borrow().owner.clone() });
    }
    ls
}

/// ls writes the listing of a directory, the owners of its entries in order, as one page.
pub fn ls(d: &Dir, out: &mut dyn Out) {
    
    let mut page = String::new();
    for l in rows(d.entries()) {
        page.push_str(&l.owner);
        page.push(';');
    }
    out.ls(&page);
}

/// head writes the name of the first entry.
pub fn head(d: &Dir, out: &mut dyn Out) {
    
    let mut it = d.entries().iter();
    let first = it.by_ref().next().unwrap();
    out.export(&first.name);
}

/// scan writes the text of the first entry that has the name to the usage line, and nothing when there is none.
pub fn scan(d: &Dir, name: &str, out: &mut dyn Out) {
    
    for e in d.entries() {
        if e.name == name {
            out.du(&e.node.read());
            return;
        }
    }
}

/// rename gives the first entry that is called old the name to, and returns the line that says so, or "" when there is no such entry.
pub fn rename(d: &mut Dir, old: &str, to: &str) -> String {
    
    for e in d.entries_mut() {
        if e.name == old {
            e.name = to.to_string();
            return old.to_string() + " -> " + to;
        }
    }
    String::new()
}

/// lookup finds a node by its name. A miss is written to the error text, with the name and the hint; a hit writes nothing.
pub fn lookup(d: &Dir, name: &str, hint: &str, out: &mut dyn Out) -> Option<NodeRef> {
    
    let n = d.open(name);
    if n.is_none() {
        out.err(&("no such file: ".to_string() + name + " (" + hint + ")"));
    }
    n
}

/// walk calls the visit for each entry in order.
pub fn walk(d: &Dir, visit: &Visit) {
    
    for e in d.entries() {
        visit(e);
    }
}
