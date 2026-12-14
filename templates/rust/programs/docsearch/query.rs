// query: the read side of docsearch: the parser, the planner and the nodes behind one trait, the search that ranks and logs, and the cache
// of the pages, keyed by the normalised query. It calls the index and rank, and gets its log and the cache's report from the entry. The
// log is shared by the search and by the cache that holds a closure over it, so it is an Rc<RefCell<..>>.
use crate::index::Index;
use crate::model::{Hit, Page, Posting, Query};
use crate::rank;
use crate::text::{analyze, analyzer_for, tokens, Analyzer, Term as Word};
use std::cell::RefCell;
use std::rc::Rc;

/// Node is a part of a query tree. matches gives the postings that satisfy it: the documents, and the positions that matched. A tree is
/// read through children (the nodes below) and terms (the words of a leaf), which the walk of the tree and its words use.
pub trait Node {
    fn matches(&self, ix: &Index) -> Vec<Posting>;

    fn children(&self) -> Vec<&dyn Node> {
        {{probe}}
        Vec::new()
    }

    fn terms(&self) -> Vec<String> {
        {{probe}}
        Vec::new()
    }
}

/// Term matches the documents that have an analysed word.
pub struct Term {
    pub text: String,
}

/// Phrase matches the documents that have its words one after the other, at the distances that they have in the query.
pub struct Phrase {
    pub terms: Vec<Word>,
}

/// Any matches what one of its nodes matches, and adds up the positions of a document.
pub struct Any {
    pub nodes: Vec<Rc<dyn Node>>,
}

/// Filter drops the documents of an author from what its node matches.
pub struct Filter {
    pub inner: Box<dyn Node>,
    pub skip: String,
}

impl Node for Term {
    fn matches(&self, ix: &Index) -> Vec<Posting> {
        {{probe}}
        ix.{{layer "qpost"}}postings(&self.text)
    }

    fn terms(&self) -> Vec<String> {
        {{probe}}
        vec![self.text.clone()]
    }
}

impl Phrase {
    /// follows says whether the other words of the phrase come after the first one at pos, in the document.
    fn follows(&self, ix: &Index, doc: usize, pos: usize) -> bool {
        {{probe}}
        for t in &self.terms[1..] {
            if !has(&ix.postings(&t.text), doc, pos + t.pos - self.terms[0].pos) {
                return false;
            }
        }
        true
    }
}

fn has(ps: &[Posting], doc: usize, pos: usize) -> bool {
    {{probe}}
    for p in ps {
        if p.doc == doc && p.pos.contains(&pos) {
            return true;
        }
    }
    false
}

impl Node for Phrase {
    fn matches(&self, ix: &Index) -> Vec<Posting> {
        {{probe}}
        let mut out = Vec::new();
        let firsts: Vec<Posting> = ix.postings(&self.terms[0].text);
        for first in &firsts {
            let mut at = Vec::new();
            let poss: &Vec<usize> = &first.pos;
            for &pos in poss {
                if self.follows(ix, first.doc, pos) {
                    at.push(pos);
                }
            }
            if !at.is_empty() {
                out.push(Posting { doc: first.doc, pos: at });
            }
        }
        out
    }

    fn terms(&self) -> Vec<String> {
        {{probe}}
        let mut ws = Vec::new();
        for t in &self.terms {
            ws.push(t.text.clone());
        }
        ws
    }
}

impl Node for Any {
    fn matches(&self, ix: &Index) -> Vec<Posting> {
        {{probe}}
        let mut all = Vec::new();
        for n in &self.nodes {
            all.extend(n.{{layer "qany"}}matches(ix));
        }
        // sort_by is stable. The positions of a posting are moved out of all, which owns its clones of them, so nothing else sees them
        // change when the positions of two postings of a document are added up.
        all.sort_by(|x, y| {
            {{probe}}
            x.doc.cmp(&y.doc)
        });
        let mut out: Vec<Posting> = Vec::new();
        for p in all {
            match out.last_mut() {
                Some(k) if k.doc == p.doc => k.pos.extend(p.pos),
                _ => out.push(p),
            }
        }
        out
    }

    fn children(&self) -> Vec<&dyn Node> {
        {{probe}}
        let mut cs: Vec<&dyn Node> = Vec::new();
        for n in &self.nodes {
            cs.push(&**n);
        }
        cs
    }
}

impl Node for Filter {
    fn matches(&self, ix: &Index) -> Vec<Posting> {
        {{probe}}
        let mut out = Vec::new();
        for p in self.inner.{{layer "qfin"}}matches(ix) {
            if ix.doc(p.doc).author != self.skip {
                out.push(p);
            }
        }
        out
    }

    fn children(&self) -> Vec<&dyn Node> {
        {{probe}}
        vec![&*self.inner]
    }
}

/// parse reads a query: bare words are terms, and the words between double quotes are a phrase. an is the analyzer of the words.
pub fn parse(q: &str, an: &mut dyn Analyzer) -> Vec<Rc<dyn Node>> {
    {{probe}}
    let mut nodes: Vec<Rc<dyn Node>> = Vec::new();
    for (i, part) in q.split('"').enumerate() {
        let ts: Vec<Word> = {{layer "qpa"}}analyze(an, part);
        if i % 2 == 1 && ts.len() > 1 {
            nodes.push(Rc::new(Phrase { terms: ts }));
            continue;
        }
        for t in ts {
            nodes.push(Rc::new(Term { text: t.text }));
        }
    }
    nodes
}

/// walk calls visit for n and for every node below it.
pub fn walk(n: &dyn Node, visit: &mut dyn FnMut(&dyn Node)) {
    {{probe}}
    {{layer "qvis"}}visit(n);
    for c in n.children() {
        walk(c, visit);
    }
}

/// words lists the words of the terms and phrases of a tree, in the order of the query.
pub fn words(n: &dyn Node) -> Vec<String> {
    {{probe}}
    let mut ws = Vec::new();
    let mut collect = |m: &dyn Node| {
        {{probe}}
        ws.extend(m.terms());
    };
    walk(n, &mut collect);
    ws
}

/// Log is where a search reports: the query line, the page line, a line for each hit, the recency line, the snippet, the slow-query alert
/// and, from the cache, the key. The entry gives it the fake writes. A log keeps the lines it cares for: the others are no-ops.
pub trait Log {
    fn query(&mut self, _line: &str) {
        {{probe}}
    }

    fn page(&mut self, _line: &str) {
        {{probe}}
    }

    fn hit(&mut self, _line: &str) {
        {{probe}}
    }

    fn recent(&mut self, _line: &str) {
        {{probe}}
    }

    fn snippet(&mut self, _line: &str) {
        {{probe}}
    }

    fn slow(&mut self, _line: &str) {
        {{probe}}
    }

    fn cache_key(&mut self, _key: &str) {
        {{probe}}
    }
}

/// Options are the switches of a search; the scenarios leave slow off.
#[derive(Clone, Copy, Default)]
pub struct Options {
    pub slow: bool,
}

/// Pair is an entry of the synonym table: a query word, and the word that is searched with it.
pub struct Pair {
    pub from: String,
    pub to: String,
}

/// norm is the lower-cased words of s, one space apart.
pub fn norm(s: &str) -> String {
    {{probe}}
    tokens(&s.to_lowercase()).join(" ")
}

fn clamp(v: i64, lo: i64, hi: i64) -> i64 {
    {{probe}}
    v.max(lo).min(hi)
}

/// synonyms are the terms that the table adds for the words, analysed like the words are.
fn synonyms(ws: &[String], table: &[Pair], an: &mut dyn Analyzer) -> Vec<Rc<dyn Node>> {
    {{probe}}
    let mut extra: Vec<Rc<dyn Node>> = Vec::new();
    for w in ws {
        for p in table {
            if p.from == *w {
                extra.push(Rc::new(Term { text: an.{{layer "qsyn"}}apply(&p.to) }));
            }
        }
    }
    extra
}

/// plan reads a query into its tree and the words of the tree, in order. The synonym table adds a term for each word that it lists.
pub fn plan(m: &Query, table: &[Pair]) -> (Box<dyn Node>, Vec<String>) {
    {{probe}}
    let mut stem = analyzer_for("stem");
    let mut nodes = {{layer "qparse"}}parse({{layer "qpt"}}&m.text, &mut *stem);
    let found = words(&Any { nodes: nodes.clone() });
    nodes.extend(synonyms(&found, table, &mut *stem));
    let root = Filter { inner: Box::new(Any { nodes }), skip: m.filter.clone() };
    let ws = {{layer "qwords"}}words(&root);
    (Box::new(root), ws)
}

/// Cache keeps pages under their keys. Every lookup reports its key to out, the log of the cache's owner.
pub struct Cache {
    out: Box<dyn Fn(&str)>,
    keys: Vec<String>,
    pages: Vec<Page>,
}

impl Cache {
    pub fn new(out: Box<dyn Fn(&str)>) -> Cache {
        {{probe}}
        Cache { out, keys: Vec::new(), pages: Vec::new() }
    }

    /// log_to is a cache that reports its keys to the cache_key of lg, which the closure shares with the search.
    pub fn log_to(lg: &Rc<RefCell<dyn Log>>) -> Cache {
        {{probe}}
        let lg = Rc::clone(lg);
        Cache::new(Box::new(move |key: &str| {
            {{probe}}
            lg.borrow_mut().{{layer "ckl"}}cache_key(key);
        }))
    }

    pub fn get(&self, key: &str) -> Option<Page> {
        {{probe}}
        {{layer "ckey"}}(self.out)(key);
        for (i, k) in self.keys.iter().enumerate() {
            if k == key {
                return Some(self.pages[i].clone());
            }
        }
        None
    }

    pub fn put(&mut self, key: &str, pg: Page) {
        {{probe}}
        self.keys.push(key.to_string());
        self.pages.push(pg);
    }
}

/// search runs a query: it logs the query and the page, answers from the cache when it can, and else matches, ranks and logs each hit. A
/// page has at least 3 hits.
pub fn search(ix: &Index, c: &mut Cache, lg: &Rc<RefCell<dyn Log>>, opt: Options, m: &Query, table: &[Pair]) -> Page {
    {{probe}}
    let (root, ws) = {{layer "splan"}}plan(m, table);
    let raw = {{layer "qnorm"}}norm({{layer "qmt"}}&m.text);
    let cursor = {{layer "qnormc"}}norm({{layer "qmc"}}&m.cursor);
    let user = analyzer_for("lower").{{layer "qlow"}}apply({{layer "qmu"}}&m.user);
    #[allow(unused_assignments)]
    let mut order = m.sort.clone();
    order = String::from("score"); // top orders by score only: the sort key is read and put aside
    lg.borrow_mut().{{layer "slog"}}query(&format!("user={} q={} f={}", user, raw, {{layer "qmf"}}m.filter));
    lg.borrow_mut().{{layer "spage"}}page(&format!("size={} cursor={} sort={}", {{layer "qms"}}m.size, cursor, order));
    if opt.slow {
        lg.borrow_mut().slow(&format!("slow q={} size={} user={}", m.text, m.size, m.user));
    }
    let key = format!("{}/{}/{}", analyzer_for("fold").{{layer "qfold"}}apply({{layer "qmn"}}&m.tenant), {{layer "qmsa"}}m.salt, ws.join(" "));
    if let Some(pg) = c.{{layer "sget"}}get(&key) {
        return pg;
    }
    // Every query of the program has at least two words, so ws[1] below is safe (a shorter one would panic).
    // The types of the four are written out: the take reads a call of a variable as a call of a function value from its `let`.
    let boost: Box<dyn Fn(&Hit) -> i64> = rank::boost({{layer "qmb"}}m.boost);
    let soon: Box<dyn Fn(&Hit) -> i64> = rank::boost(3);
    let tagged: Box<dyn Fn(&Hit) -> String> = rank::label({{layer "qmn2"}}&m.tenant);
    let plain: Box<dyn Fn(&Hit) -> String> = rank::label("rank");
    let mut hits = Vec::new();
    let posts: Vec<Posting> = root.{{layer "smatch"}}matches(ix);
    for post in &posts {
        let d = ix.{{layer "sdoc"}}doc(post.doc);
        let mut h = Hit { doc: post.doc, score: post.pos.len() as i64, ..Hit::default() };
        // The file name and the language hint are highlighted too, though the words rarely match them: this makes those Hit fields pass through text.
        {{layer "hti"}}h.title = {{layer "hhl"}}rank::highlight(&d.title, &ws);
        {{layer "hau"}}h.author = {{layer "hhla"}}rank::highlight(&d.author, &ws);
        {{layer "hfi"}}h.file = {{layer "hhlf"}}rank::highlight(&d.file, &ws);
        {{layer "hla"}}h.lang = {{layer "hhll"}}rank::highlight(&d.lang, &ws);
        {{layer "hsn"}}h.snip = {{layer "ssn"}}rank::snippet(&d.body, &ws[1], 2);
        hits.push(h);
    }
    let best: Vec<Hit> = {{layer "stop"}}rank::top(&hits, clamp({{layer "qmsk"}}m.size, 3, 50) as usize, &boost);
    for h in &best {
        let label = {{layer "ssort"}}tagged(h);
        let score = {{layer "sprim"}}boost(h);
        lg.borrow_mut().{{layer "shit"}}hit(&format!("{} {}", label, score));
        let tag = {{layer "splain"}}plain(h);
        let recency = soon(h);
        lg.borrow_mut().{{layer "srec"}}recent(&format!("{} {}", tag, recency));
        lg.borrow_mut().{{layer "ssnl"}}snippet({{layer "hsl"}}&h.snip);
    }
    let pg = Page { hits: best, total: hits.len() };
    c.put(&key, pg.clone());
    pg
}
