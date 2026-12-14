// A small full-text search engine with two phases and state between them: documents are analysed into an inverted index (write), and the
// snapshot of the index is flushed when the scenario ends.
use crate::effects::{Effects, Mirror};
use crate::feed::{article, feed, file_name, ghost, note, revision, wire};
use crate::index::{Index, Options};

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
