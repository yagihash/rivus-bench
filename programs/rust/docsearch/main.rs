// A small full-text search engine with two phases and state between them: documents are analysed into an inverted index (write), and the
// snapshot of the index is flushed when the scenario ends.
use crate::effects::{Effects, Mirror, Muted, Qlog, Quiet};
use crate::feed::{article, faq, feed, file_name, ghost, manual, note, primer, request, revision, session, synonyms, wire};
use crate::index::{Index, Options};
use crate::model::Query;
use crate::query::{self, Cache, Log};
use std::cell::RefCell;
use std::rc::Rc;

/// ds_ingest feeds the primary index a document with the sources and a note, and the mirror a ghost; both flush when it returns (the
/// mirror first). The switches of the index are off.
pub fn ds_ingest() {
    
    let mut ix = Index::open(Box::new(Effects::new()), Options { verbose: false, dump: false });
    let mut mx = Index::open(Box::new(Mirror::new()), Options::default());
    for d in feed(wire(&[article(), note()])) {
        ix.add(d);
    }
    mx.add(ghost());
}

/// ds_update indexes a note and then replaces it by a revision, whose title and author are sources.
pub fn ds_update() {
    
    let mut ix = Index::open(Box::new(Effects::new()), Options::default());
    let id = ix.add(note());
    for d in feed(wire(&[revision()])) {
        ix.update(id, d);
    }
}

/// ds_delete adds a note and the document, removes the document by its file name, and removes it again: the second time the file is
/// unknown.
pub fn ds_delete() {
    
    let mut ix = Index::open(Box::new(Effects::new()), Options::default());
    ix.add(note());
    ix.add(article());
    ix.remove_file(&file_name());
    ix.remove_file(&file_name());
}

/// load indexes the documents of the search scenarios; they come over the fake connection, like those of ds_ingest.
fn load(ix: &mut Index) {
    
    for d in feed(wire(&[article(), manual(), note(), primer(), faq()])) {
        ix.add(d);
    }
}

/// load_plain indexes the same documents with none that holds a source: the repeat scenario asks about the cache, not about the documents.
fn load_plain(ix: &mut Index) {
    
    for d in feed(wire(&[ghost(), manual(), note(), primer(), faq()])) {
        ix.add(d);
    }
}

/// ds_search runs one query of a client against the index, and the cache reports its key to the query log. The slow-query switch is off.
pub fn ds_search() {
    
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load(&mut ix);
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Qlog::new()));
    let mut c = Cache::log_to(&lg);
    query::search(&ix, &mut c, &lg, query::Options { slow: false }, &session(request()), &synonyms());
}

/// ds_repeat asks one query twice of the primary tenant (the second answer is the cache's), and a constant query of the second tenant,
/// which has a cache and a log of its own.
pub fn ds_repeat() {
    
    let mut ix = Index::open(Box::new(Muted), Options::default());
    load_plain(&mut ix);
    let lg: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Qlog::new()));
    let lg2: Rc<RefCell<dyn Log>> = Rc::new(RefCell::new(Quiet::new()));
    let mut warm = Cache::log_to(&lg);
    let mut cold = Cache::log_to(&lg2);
    let q = session(Query { text: "guides manual \"search engine\"".into(), size: 5, ..Query::default() });
    query::search(&ix, &mut warm, &lg, query::Options::default(), &q, &[]);
    query::search(&ix, &mut warm, &lg, query::Options::default(), &q, &[]);
    let second = Query { text: "search engine".into(), size: 5, tenant: "acme".into(), user: "guest".into(), ..Query::default() };
    query::search(&ix, &mut cold, &lg2, query::Options::default(), &second, &[]);
}
