// feed: the documents of the scenarios, and the connection that they come over. The fields of a document are the sources.
use crate::fakes_conn::{Conn, Frame};
use crate::model::Doc;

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
