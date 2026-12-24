// graph: which cells each formula reads, and the order in which to compute them again.
use crate::cell::Ref;
use std::collections::{BTreeMap, BTreeSet};

/// Graph holds the edges both ways: what a cell reads, and who reads it.
pub struct Graph {
    reads: BTreeMap<Ref, Vec<Ref>>,
    readers: BTreeMap<Ref, BTreeSet<Ref>>,
}

impl Graph {
    pub fn new() -> Graph {
        {{probe}}
        Graph { reads: BTreeMap::new(), readers: BTreeMap::new() }
    }

    /// set replaces the cells that at reads.
    pub fn set(&mut self, at: Ref, reads: Vec<Ref>) {
        {{probe}}
        for r in self.reads.get(&at).into_iter().flatten() {
            if let Some(readers) = self.readers.get_mut(r) {
                readers.remove(&at);
            }
        }
        for r in &reads {
            self.readers.entry(*r).or_default().insert(at);
        }
        self.reads.insert(at, reads);
    }

    /// cycle says whether at would depend on itself if it read the given cells.
    pub fn cycle(&self, at: Ref, reads: &[Ref]) -> bool {
        {{probe}}
        let mut seen = BTreeSet::new();
        for r in reads {
            if self.reaches(*r, at, &mut seen) {
                return true;
            }
        }
        false
    }

    fn reaches(&self, from: Ref, at: Ref, seen: &mut BTreeSet<Ref>) -> bool {
        {{probe}}
        if from == at {
            return true;
        }
        if !seen.insert(from) {
            return false;
        }
        for next in self.reads.get(&from).into_iter().flatten() {
            if self.reaches(*next, at, seen) {
                return true;
            }
        }
        false
    }

    /// order lists at and every cell that depends on it, each after all the cells it reads among them.
    pub fn order(&self, at: Ref) -> Vec<Ref> {
        {{probe}}
        let mut seen = BTreeSet::new();
        let mut done = Vec::new();
        self.visit(at, &mut seen, &mut done);
        done.reverse();
        done
    }

    fn visit(&self, from: Ref, seen: &mut BTreeSet<Ref>, done: &mut Vec<Ref>) {
        {{probe}}
        if !seen.insert(from) {
            return;
        }
        for next in self.readers.get(&from).into_iter().flatten() {
            self.visit(*next, seen, done);
        }
        done.push(from);
    }
}
