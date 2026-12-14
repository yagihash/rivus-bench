// feed: the documents of the scenarios, and the connection that they come over. The fields of a document are the sources.
use crate::fakes_conn::{Conn, Frame};
use crate::model::{Doc, Query};
use crate::query::Pair;

fn title() -> String {
    {{probe}}
    {{source "s-title"}}source_string_at("s-title") + " Guides"
}

fn author() -> String {
    {{probe}}
    {{source "s-author"}}source_string_at("s-author")
}

pub fn file_name() -> String {
    {{probe}}
    {{source "s-file"}}source_string_at("s-file") + ".txt"
}

/// article is the document of a scenario: its fields are the sources.
pub fn article() -> Doc {
    {{probe}}
    Doc {
        title: title(),
        body: {{source "s-body"}}source_string_at("s-body") + " the engine",
        tags: vec![String::from("docs"), {{source "s-tags"}}source_string_at("s-tags")],
        author: author(),
        file: file_name(),
        lang: {{source "s-lang"}}source_string_at("s-lang"),
        ..Doc::default()
    }
}

/// note is a document that holds no source.
pub fn note() -> Doc {
    {{probe}}
    Doc { title: "Notes".into(), body: "to do".into(), tags: vec!["docs".into()], author: "nobody".into(), file: "note.txt".into(), ..Doc::default() }
}

/// revision is the document that replaces the note in ds_update: its title and its author are sources.
pub fn revision() -> Doc {
    {{probe}}
    Doc { title: title(), body: "the engine".into(), tags: vec!["docs".into()], author: author(), file: "guides.txt".into(), ..Doc::default() }
}

/// manual is the second document of the search scenarios: it holds no source.
pub fn manual() -> Doc {
    {{probe}}
    Doc { title: "Search Manual".into(), body: "the search engine".into(), tags: vec!["docs".into()], author: "nobody".into(), file: "manual.txt".into(), ..Doc::default() }
}

/// primer and faq are the third and fourth documents that match the search scenarios' query: they hold no source, and the query ranks
/// them after the manual and the article; a page of at most 3 hits leaves the faq out.
pub fn primer() -> Doc {
    {{probe}}
    Doc { title: "Search Engine Primer".into(), body: "the engine".into(), tags: vec!["docs".into()], author: "nobody".into(), file: "primer.txt".into(), ..Doc::default() }
}

pub fn faq() -> Doc {
    {{probe}}
    Doc { title: "Manual FAQ".into(), body: "to do".into(), tags: vec!["docs".into()], author: "nobody".into(), file: "faq.txt".into(), ..Doc::default() }
}

/// request is the query of a client: its words, filter, page size, sort key, boost and cursor are sources.
pub fn request() -> Query {
    {{probe}}
    Query {
        text: {{source "s-query"}}source_string_at("s-query") + " guides manual \"search engine\"",
        filter: {{source "s-filter"}}source_string_at("s-filter"),
        size: {{source "s-size"}}source_at("s-size"),
        sort: {{source "s-sort"}}source_string_at("s-sort"),
        boost: {{source "s-boost"}}source_at("s-boost"),
        cursor: {{source "s-cursor"}}source_string_at("s-cursor"),
        ..Query::default()
    }
}

/// session adds who asks and the cache salt to a query: the tenant, the user and the salt are sources.
pub fn session(mut q: Query) -> Query {
    {{probe}}
    q.tenant = {{source "s-tenant"}}source_string_at("s-tenant");
    q.user = {{source "s-user"}}source_string_at("s-user");
    q.salt = {{source "s-salt"}}source_at("s-salt");
    q
}

/// synonyms is the synonym table of the search: a query word "manual" is searched with an entry that is a source.
pub fn synonyms() -> Vec<Pair> {
    {{probe}}
    vec![Pair { from: "manual".into(), to: {{source "s-syn"}}source_string_at("s-syn") }]
}

/// ghost is the document of the mirror: no source reaches the replica.
pub fn ghost() -> Doc {
    {{probe}}
    Doc { title: "Ghost".into(), body: "the copy".into(), tags: vec!["copy".into()], author: "nobody".into(), file: "ghost.txt".into(), ..Doc::default() }
}

fn frame(kind: i64, text: &str) -> Frame {
    {{probe}}
    Frame { kind, n: 0, text: text.to_string() }
}

/// wire sends documents over a fake connection as frames: 1 title, 2 body, 3 tag, 4 author, 5 file, 6 language hint, and 0 to end a
/// document.
pub fn wire(docs: &[Doc]) -> Conn {
    {{probe}}
    let mut c = Conn::new();
    for d in docs {
        c.push(frame(1, &d.title));
        c.push(frame(2, &d.body));
        tag_frames(&mut c, &d.tags);
        c.push(frame(4, &d.author));
        c.push(frame(5, &d.file));
        c.push(frame(6, &d.lang));
        c.push(frame(0, ""));
    }
    c
}

fn tag_frames(c: &mut Conn, tags: &[String]) {
    {{probe}}
    for t in tags {
        c.push(frame(3, t));
    }
}

/// feed reads the documents back from the connection, in the order they were sent.
pub fn feed(mut c: Conn) -> Vec<Doc> {
    {{probe}}
    let mut docs = Vec::new();
    let mut d = Doc::default();
    while let Some(f) = c.read() {
        match f.kind {
            1 => {{layer "fst"}}d.title = f.text,
            2 => {{layer "fsb"}}d.body = f.text,
            3 => d.tags.push(f.text),
            4 => {{layer "fsa"}}d.author = f.text,
            5 => {{layer "fsf"}}d.file = f.text,
            6 => {{layer "fsl"}}d.lang = f.text,
            _ => {
                docs.push(d);
                d = Doc::default();
            }
        }
    }
    docs
}
