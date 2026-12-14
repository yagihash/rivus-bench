// A small full-text search engine with two phases and state between them: documents are analysed into an inverted index (write), and the
// snapshot of the index is flushed when the scenario ends.
use crate::effects::{Effects, Mirror, Muted, Outbox, Qlog, Quiet, Replica, Sidebox, Silent};
use crate::feed::{article, faq, feed, file_name, ghost, manual, note, primer, request, revision, session, synonyms, wire};
use crate::index::{Index, Options};
use crate::model::Query;
use crate::query::{self, Cache, Log};
use crate::report;
use std::cell::RefCell;
use std::rc::Rc;

/// ds_ingest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns (the
/// mirror first). The switches of the index are off.
pub fn ds_ingest() {
    {{probe}}
    let mut ix = Index::open(Box::new(Effects::new()), Options { verbose: false, dump: false });
    let mut mx = Index::open(Box::new(Mirror::new()), Options::default());
    for d in {{layer "fd"}}feed(wire(&[article(), note()])) {
        ix.{{layer "add"}}add(d);
    }
    mx.add(ghost());
}

/// ds_update indexes a note and then replaces it by a revision, whose title and author are sources.
pub fn ds_update() {
    {{probe}}
    let mut ix = Index::open(Box::new(Effects::new()), Options::default());
    let id = ix.{{layer "adda"}}add(note());
    for d in {{layer "fu"}}feed(wire(&[revision()])) {
        ix.{{layer "upd"}}update(id, d);
    }
}

/// ds_delete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is
/// unknown.
pub fn ds_delete() {
    {{probe}}
    let mut ix = Index::open(Box::new(Effects::new()), Options::default());
    ix.add(note());
    ix.{{layer "addd"}}add(article());
    ix.remove_file(&file_name());
    ix.{{layer "rmf"}}remove_file(&file_name());
}

/// load indexes the documents of the search scenarios; they come over the fake connection, like those of ds_ingest.
fn load(ix: &mut Index) {
    {{probe}}
    for d in {{layer "ld"}}feed(wire(&[article(), manual(), note(), primer(), faq()])) {
        ix.{{layer "lda"}}add(d);
    }
}

/// load_plain indexes the same documents with none that holds a source: the repeat scenario asks about the cache, not about the documents.
fn load_plain(ix: &mut Index) {
    {{probe}}
    for d in feed(wire(&[ghost(), manual(), note(), primer(), faq()])) {
        ix.add(d);
    }
}

/// ds_search runs one query of a client against the index, and the cache reports its key to the query log. The slow-query switch is off.
pub fn ds_search() {
    {{probe}}
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load(&mut ix);
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Qlog::new()));
    let mut c = Cache::log_to(&lg);
    {{layer "se"}}query::search(&ix, &mut c, &lg, query::Options { slow: false }, &session(request()), &synonyms());
}

/// ds_repeat asks one query twice of the primary tenant (the second answer is the cache's), and a constant query of the second tenant,
/// which has a cache and a log of its own.
pub fn ds_repeat() {
    {{probe}}
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load_plain(&mut ix);
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Qlog::new()));
    let lg2: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Quiet::new()));
    let mut warm = Cache::log_to(&lg);
    let mut cold = Cache::log_to(&lg2);
    let q = session(Query { text: "guides manual \"search engine\"".into(), size: 5, ..Query::default() });
    {{layer "sr1"}}query::search(&ix, &mut warm, &lg, query::Options::default(), &q, &[]);
    {{layer "sr2"}}query::search(&ix, &mut warm, &lg, query::Options::default(), &q, &[]);
    let second = Query { text: "search engine".into(), size: 5, tenant: "acme".into(), user: "guest".into(), ..Query::default() };
    query::search(&ix, &mut cold, &lg2, query::Options::default(), &second, &[]);
}

/// ds_report reports the page of one query of the primary tenant (the page, the export, the metric and the audit line), and of a constant
/// query of the second tenant, whose out keeps only the metric and the audit line. The trace switch is off.
pub fn ds_report() {
    {{probe}}
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load(&mut ix);
    let q = session(request());
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Silent));
    let pg = {{layer "rpsearch"}}query::search(&ix, &mut Cache::log_to(&lg), &lg, query::Options::default(), &q, &synonyms());
    {{layer "rprender"}}report::render(&ix, &mut Outbox::new(), report::Options { trace: false, ..report::Options::default() }, &q, &pg);
    let second = Query { text: "manual engine".into(), size: 5, tenant: "acme".into(), user: "guest".into(), ..Query::default() };
    let pg2 = query::search(&ix, &mut Cache::log_to(&lg), &lg, query::Options::default(), &second, &[]);
    report::render(&ix, &mut Sidebox::new(), report::Options::default(), &second, &pg2);
}

/// ds_miss asks an index with no document: the page is empty, and the report is the error text.
pub fn ds_miss() {
    {{probe}}
    let ix = Index::open(Box::new(Muted), Options::default());
    let q = session(request());
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Silent));
    let pg = query::search(&ix, &mut Cache::log_to(&lg), &lg, query::Options::default(), &q, &[]);
    {{layer "rpmiss"}}report::render(&ix, &mut Outbox::new(), report::Options::default(), &q, &pg);
}

/// ds_suggest lists the terms of the primary index, and of the mirror, which holds only the ghost.
pub fn ds_suggest() {
    {{probe}}
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load(&mut ix);
    let mut mx = Index::open(Box::new(Muted), Options::default());
    mx.add(ghost());
    {{layer "rpsg"}}report::suggest(&ix, &mut Outbox::new(), "terms", 20);
    report::suggest(&mx, &mut Replica::new(), "terms", 20);
}

/// ds_slow raises the alert of a slow query: the switch is on, and nothing else is run.
pub fn ds_slow() {
    {{probe}}
    {{layer "rpslow"}}report::slow(&mut Outbox::new(), report::Options { alert: true, ..report::Options::default() }, &session(request()));
}
