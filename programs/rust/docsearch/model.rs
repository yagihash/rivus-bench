// model: the types that every layer of docsearch shares: the documents that are indexed, the postings of the index, and the hits, queries
// and pages of the read side.

/// Doc is a document as the feed reads it. The index keeps all of it in its store; only the title and the author go into the snapshot's
/// store section.
#[derive(Clone, Default)]
pub struct Doc {
    pub id: usize,
    pub title: String,
    pub body: String,
    pub tags: Vec<String>,
    pub author: String,
    pub file: String,
    pub lang: String,
}

/// Posting says that a term occurs in a document, at these token positions.
#[derive(Clone)]
pub struct Posting {
    pub doc: usize,
    pub pos: Vec<usize>,
}

/// Hit is a document that matched a query, with its score and the stored fields that the page shows: the title, the author, the file and
/// the language hint with the words of the query highlighted, and the snippet of the body.
#[derive(Clone, Default)]
pub struct Hit {
    pub doc: usize,
    pub score: i64,
    pub title: String,
    pub author: String,
    pub file: String,
    pub lang: String,
    pub snip: String,
}

/// Query is a search as a client sends it: the words, a filter on the author that drops its documents, the page size, the key to sort by,
/// a boost for the score, the tenant and the user who ask, the cursor of the page and a salt for the cache.
#[derive(Clone, Default)]
pub struct Query {
    pub text: String,
    pub filter: String,
    pub size: i64,
    pub sort: String,
    pub boost: i64,
    pub tenant: String,
    pub user: String,
    pub cursor: String,
    pub salt: i64,
}

/// Page is one page of hits.
#[derive(Clone, Default)]
pub struct Page {
    pub hits: Vec<Hit>,
    pub total: usize,
}
