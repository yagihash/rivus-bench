// report: the visitor pipeline of a walk: a walk calls one visit for each entry, and the decorators wrap a visit in another one. The pipeline
// is built by a fold over a list of decorators, not written nested; each decorator returns a closure that captures the next one. A quota is
// a stage that carries a value with a field, and a manifest is a maker that returns closures that return closures.
use crate::model::Out;
use crate::tree::{Entry, Visit};
use std::cell::RefCell;
use std::rc::Rc;

/// OutRef is an out that the closures of a pipeline share with the scenario.
pub type OutRef = Rc<RefCell<dyn Out>>;

/// Decorator wraps a visit in another one.
pub type Decorator = Box<dyn FnOnce(Visit) -> Visit>;

/// build wraps the base visit in the decorators, the first of the list outermost.
pub fn build(base: Visit, ds: Vec<Decorator>) -> Visit {
    
    let mut v = base;
    for d in ds.into_iter().rev() {
        v = d(v);
    }
    v
}

/// filter passes on the entries that have a name.
pub fn filter() -> Decorator {
    
    Box::new(|next: Visit| -> Visit {
        
        Rc::new(move |e: &Entry| {
            
            if e.name != "" {
                next(e);
            }
        })
    })
}

/// Counter is a count that a decorator keeps.
#[derive(Default)]
pub struct Counter {
    pub n: usize,
}

/// count counts the entries that it passes on.
pub fn count(c: Rc<RefCell<Counter>>) -> Decorator {
    
    Box::new(move |next: Visit| -> Visit {
        
        Rc::new(move |e: &Entry| {
            
            c.borrow_mut().n += 1;
            next(e);
        })
    })
}

/// gate passes on the entries that are not called skip.
pub fn gate(skip: &str) -> Decorator {
    
    let skip = skip.to_string();
    Box::new(move |next: Visit| -> Visit {
        
        Rc::new(move |e: &Entry| {
            
            if e.name != skip {
                next(e);
            }
        })
    })
}

/// label writes the label and the name of each entry to the audit line, and passes it on.
pub fn label(out: OutRef, label: &str) -> Decorator {
    
    let label = label.to_string();
    Box::new(move |next: Visit| -> Visit {
        
        Rc::new(move |e: &Entry| {
            
            out.borrow_mut().audit(&(label.clone() + ":" + &e.name));
            next(e);
        })
    })
}

/// Quota is a limit that a stage reports.
pub struct Quota {
    pub limit: String,
}

/// Stage is a decorator with a name; a list of stages is what a caller picks from.
pub struct Stage {
    pub name: String,
    pub apply: Decorator,
}

/// quota_stage is a stage that writes the limit of its quota for each entry.
pub fn quota_stage(out: OutRef, q: Quota) -> Stage {
    
    Stage {
        name: "quota".to_string(),
        apply: Box::new(move |next: Visit| -> Visit {
            
            Rc::new(move |e: &Entry| {
                
                out.borrow_mut().quota(&q.limit);
                next(e);
            })
        }),
    }
}

pub type Emit = Box<dyn FnOnce(&mut dyn Out)>;
pub type Level4 = Box<dyn FnOnce(&str) -> Emit>;
pub type Level3 = Box<dyn FnOnce(&str) -> Level4>;
pub type Level2 = Box<dyn FnOnce(&str) -> Level3>;
pub type Level1 = Box<dyn FnOnce(&str) -> Level2>;

/// manifest is a maker: it takes the label and returns a closure that returns a closure, five levels down to the one that writes.
pub fn manifest(label: &str) -> Level1 {
    
    let label = label.to_string();
    Box::new(move |a: &str| -> Level2 {
        
        let a = a.to_string();
        Box::new(move |b: &str| -> Level3 {
            
            let b = b.to_string();
            Box::new(move |c: &str| -> Level4 {
                
                let c = c.to_string();
                Box::new(move |d: &str| -> Emit {
                    
                    let d = d.to_string();
                    Box::new(move |out: &mut dyn Out| {
                        
                        out.manifest(&(label + &a + &b + &c + &d));
                    })
                })
            })
        })
    })
}
