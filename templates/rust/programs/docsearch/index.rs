// index: the inverted index of docsearch. A document is analysed into terms, and the terms go into the shard of the document as postings:
// the documents that have the term, and the positions in them. A shard has one dictionary for every field; the analyzers remember which
// terms they produced, so the snapshot has a section for each analyzer. The store keeps the documents. The snapshot is flushed when the
// Index is dropped, the last thing that a scenario does with it.
use crate::model::{Doc, Posting};
use crate::text::{analyze, analyzer_for, Analyzer};
use std::collections::BTreeMap;

/// Out is where the index reports: the snapshot (a section for each dictionary and one for the stored documents), the audit file and the
/// error text. The entry gives it the fake writes. An out keeps the lines it cares for: the others are no-ops.
pub trait Out {
    fn terms(&mut self, _line: &str) {
        {{probe}}
    }

    fn tags(&mut self, _line: &str) {
        {{probe}}
    }

    fn names(&mut self, _line: &str) {
        {{probe}}
    }

    fn docs(&mut self, _line: &str) {
        {{probe}}
    }

    fn audit(&mut self, _line: &str) {
        {{probe}}
    }

    fn err(&mut self, _text: &str) {
        {{probe}}
    }
}

/// Options are the switches of an index; the scenarios leave both off.
#[derive(Clone, Copy, Default)]
pub struct Options {
    pub verbose: bool,
    pub dump: bool,
}

/// EDITOR is the author that update stamps on a document it has replaced.
pub const EDITOR: &str = "editor";

/// Dict is the dictionary of a shard; its terms are in order, so no output of the index depends on the order of a map.
type Dict = BTreeMap<String, Vec<Posting>>;

/// Index is a set of shards and the store of the documents; a document lives in the shard that its id picks.
pub struct Index {
    opt: Options,
    out: Box<dyn Out>,
    shards: Vec<Dict>,
    docs: BTreeMap<usize, Doc>,
    files: BTreeMap<String, usize>,
    next: usize,
    stem: Box<dyn Analyzer>,
    lower: Box<dyn Analyzer>,
    fold: Box<dyn Analyzer>,
}

/// post records that a term occurs in doc at pos: a new posting, or one more position of the last posting when it is of the same document.
fn post(ps: &mut Vec<Posting>, doc: usize, pos: usize) {
    {{probe}}
    match ps.last_mut() {
        Some(p) if p.doc == doc => p.pos.push(pos),
        _ => ps.push(Posting { doc, pos: vec![pos] }),
    }
}

/// fill puts the terms of s, analysed by a, into dst.
fn fill(dst: &mut Dict, a: &mut dyn Analyzer, doc: usize, s: &str) {
    {{probe}}
    let terms = {{layer "ana"}}analyze(a, s);
    for t in &terms {
        {{layer "pst"}}post(dst.entry(t.text.clone()).or_default(), doc, t.pos);
    }
}

fn first(tags: &[String]) -> String {
    {{probe}}
    tags.first().cloned().unwrap_or_default()
}

impl Index {
    /// open makes an Index that reports to out, with two empty shards.
    pub fn open(out: Box<dyn Out>, opt: Options) -> Index {
        {{probe}}
        Index {
            opt,
            out,
            shards: vec![Dict::new(), Dict::new()],
            docs: BTreeMap::new(),
            files: BTreeMap::new(),
            next: 0,
            stem: analyzer_for("stem"),
            lower: analyzer_for("lower"),
            fold: analyzer_for("fold"),
        }
    }

    /// put indexes the text of d into its shard, and keeps the document and its file name.
    fn put(&mut self, d: &Doc) {
        {{probe}}
        let n = self.shards.len();
        let s = &mut self.shards[d.id % n];
        {{layer "ixt"}}fill(s, &mut *self.stem, d.id, &d.title);
        {{layer "ixb"}}fill(s, &mut *self.stem, d.id, &d.body);
        {{layer "ixg"}}fill(s, &mut *self.lower, d.id, &d.tags.join(" "));
        {{layer "ixa"}}fill(s, &mut *self.fold, d.id, &d.author);
        {{layer "dput"}}self.docs.insert(d.id, d.clone());
        self.files.insert(d.file.clone(), d.id);
    }

    /// add indexes a document, gives it the next id and audits it.
    pub fn add(&mut self, doc: Doc) -> usize {
        {{probe}}
        let mut d = doc;
        d.id = self.next;
        self.next += 1;
        self.put(&d);
        let tag = first(&d.tags);
        self.out.{{layer "aud"}}audit(&format!("add {} {} #{}", d.id, {{layer "adf"}}d.file, tag));
        if self.opt.verbose {
            self.out.audit(&format!("title {}", d.title));
        }
        if self.opt.dump {
            self.out.err(&format!("dump {}", d.body));
        }
        d.id
    }

    /// update replaces a document: the new text is indexed in place of the old one, and the author of the revision is the editor.
    pub fn update(&mut self, id: usize, doc: Doc) -> bool {
        {{probe}}
        if !self.docs.contains_key(&id) {
            self.out.err(&format!("no such document {}", id));
            return false;
        }
        self.discard(id);
        let mut d = doc;
        d.id = id;
        d.author = EDITOR.to_string();
        self.put(&d);
        self.out.audit(&format!("update {} {} by {}", id, d.file, d.author));
        true
    }

    /// remove_file drops the document that was read from file. A file that no document came from is an error.
    pub fn remove_file(&mut self, file: &str) -> bool {
        {{probe}}
        let Some(&id) = self.files.get(file) else {
            self.out.{{layer "er"}}err(&format!("no such file {}", file));
            return false;
        };
        let stored = {{layer "rdget"}}self.docs.get(&id).cloned().unwrap_or_default();
        self.out.{{layer "raud"}}audit(&format!("remove {} {}", id, {{layer "rdfile"}}stored.file));
        self.discard(id);
        true
    }

    /// discard removes the postings, the stored document and the file entry of a document.
    fn discard(&mut self, id: usize) {
        {{probe}}
        for s in self.shards.iter_mut() {
            strip(s, id);
        }
        if let Some(d) = self.docs.remove(&id) {
            self.files.remove(&d.file);
        }
    }

    /// flush writes the snapshot: the terms of each analyzer, shard by shard, and then the stored documents by id.
    fn flush(&mut self) {
        {{probe}}
        let out = &mut self.out;
        for s in &self.shards {
            let mut w = |l: &str| {
                {{probe}}
                out.{{layer "dwt"}}terms(l);
            };
            dump(s, &*self.stem, &mut w);
            let mut w = |l: &str| {
                {{probe}}
                out.{{layer "dwg"}}tags(l);
            };
            dump(s, &*self.lower, &mut w);
            let mut w = |l: &str| {
                {{probe}}
                out.{{layer "dwn"}}names(l);
            };
            dump(s, &*self.fold, &mut w);
        }
        let ids: Vec<usize> = self.docs.keys().copied().collect();
        for id in ids {
            let d = {{layer "dget"}}self.docs.get(&id).cloned().unwrap_or_default();
            self.out.{{layer "dd"}}docs(&format!("{} {} by {}", id, {{layer "dtit"}}d.title, d.author));
        }
    }

    /// postings is the postings of a term, shard by shard and sorted by document.
    pub fn postings(&self, term: &str) -> Vec<Posting> {
        {{probe}}
        let mut out = Vec::new();
        for s in &self.shards {
            if let Some(ps) = {{layer "pget"}}s.get(term) {
                out.extend(ps.iter().cloned());
            }
        }
        out.sort_by(|x, y| {
            {{probe}}
            x.doc.cmp(&y.doc)
        });
        out
    }

    /// terms lists the terms that the analyzer of a field ("terms": Stem, "tags": Lower or "names": Fold) produced and that the index
    /// still has, once each and in order.
    pub fn terms(&self, field: &str) -> Vec<String> {
        {{probe}}
        let a: &dyn Analyzer = match field {
            "tags" => &*self.lower,
            "names" => &*self.fold,
            _ => &*self.stem,
        };
        let mut live = Vec::new();
        for t in vocab(a) {
            for s in &self.shards {
                if s.contains_key(&t) {
                    live.push(t);
                    break;
                }
            }
        }
        live
    }

    /// doc is the stored document with the id.
    pub fn doc(&self, id: usize) -> Doc {
        {{probe}}
        self.docs.get(&id).cloned().unwrap_or_default()
    }
}

/// The deferred call of an index: the snapshot is written when the scenario's last use of it is over. Locals drop in the reverse order of
/// their declaration, so the index that was opened last is flushed first.
impl Drop for Index {
    fn drop(&mut self) {
        {{probe}}
        self.flush();
    }
}

fn strip(m: &mut Dict, id: usize) {
    {{probe}}
    for ps in m.values_mut() {
        ps.retain(|po| {
            {{probe}}
            po.doc != id
        });
    }
    m.retain(|_, ps| {
        {{probe}}
        !ps.is_empty()
    });
}

/// positions is a posting's positions as pos,pos,.
fn positions(ps: &[usize]) -> String {
    {{probe}}
    let mut s = String::new();
    for pos in ps {
        s += &format!("{},", pos);
    }
    s
}

/// line is the snapshot line of a term: the term, then each posting as doc:pos,pos,.
fn line(t: &str, ps: &[Posting]) -> String {
    {{probe}}
    let mut s = t.to_string();
    for p in ps {
        s += &format!(" {}:{}", p.doc, positions(&p.pos));
    }
    s
}

/// vocab is the terms that an analyzer produced, once each and in order.
fn vocab(a: &dyn Analyzer) -> Vec<String> {
    {{probe}}
    let mut vs = a.{{layer "avo"}}vocab().to_vec();
    vs.sort();
    vs.dedup();
    vs
}

/// dump writes the terms of an analyzer that the dictionary still has.
fn dump(m: &Dict, a: &dyn Analyzer, w: &mut dyn FnMut(&str)) {
    {{probe}}
    for t in vocab(a) {
        if let Some(ps) = m.get(&t) {
            let l = line(&t, ps);
            {{layer "dw"}}w(&l);
        }
    }
}
