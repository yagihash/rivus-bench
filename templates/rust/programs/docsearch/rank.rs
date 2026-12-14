// rank: scores and orders hits. A scorer is a closure that a maker returns: the maker captures its weight or boost, so two scorers of one
// maker differ only in what they captured. A scorer is shared (one of them is in two chains), so it is an Rc. top keeps the best hits and
// snippet cuts the text around a word. The corpus is ASCII, so the width of a window counts bytes, chars and UTF-16 units alike.
use crate::model::Hit;
use crate::text::{analyzer_for, tokens};
use std::rc::Rc;

/// Scorer gives the score of a hit.
pub type Scorer = Rc<dyn Fn(&Hit) -> i64>;

/// Labeler shows a hit as text.
pub type Labeler = Rc<dyn Fn(&Hit) -> String>;

/// weight scores a hit as its term frequency times w.
pub fn weight(w: i64) -> Scorer {
    {{probe}}
    Rc::new(move |h: &Hit| {
        {{probe}}
        h.score * w
    })
}

/// boost scores a hit as its term frequency plus by.
pub fn boost(by: i64) -> Scorer {
    {{probe}}
    Rc::new(move |h: &Hit| {
        {{probe}}
        h.score + by
    })
}

/// label makes the function that shows a hit as its title under a tag.
pub fn label(tag: &str) -> Labeler {
    {{probe}}
    let tag = tag.to_string();
    Rc::new(move |h: &Hit| {
        {{probe}}
        format!("{}:{}", tag, {{layer "rlt"}}h.title)
    })
}

/// highlight is the words of s, with the ones that stem to a word of the query in brackets.
pub fn highlight(s: &str, words: &[String]) -> String {
    {{probe}}
    let mut out = Vec::new();
    let toks: Vec<String> = {{layer "rhtok"}}tokens(s);
    for t in toks {
        let mut t = t;
        if words.contains(&analyzer_for("stem").apply(&t)) {
            t = format!("[{}]", t);
        }
        out.push(t);
    }
    out.join(" ")
}

/// top keeps the k best hits by sc, the lower document first among equals.
pub fn top(hs: &[Hit], k: usize, sc: &Scorer) -> Vec<Hit> {
    {{probe}}
    let mut out = hs.to_vec();
    out.sort_by(|x, y| {
        {{probe}}
        let a = {{layer "rtop"}}sc(x);
        let b = sc(y);
        b.cmp(&a).then(x.doc.cmp(&y.doc))
    });
    out.truncate(k);
    out
}

/// snippet is the words of body around the first word that stems to w, width words on each side; a body without w starts at its first
/// word.
pub fn snippet(body: &str, w: &str, width: usize) -> String {
    {{probe}}
    let ws: Vec<String> = {{layer "rtok"}}tokens(body);
    let mut at = 0;
    for (i, t) in ws.iter().enumerate() {
        if {{layer "rsn"}}analyzer_for("stem").apply(t) == w {
            at = i;
            break;
        }
    }
    ws[at.saturating_sub(width)..ws.len().min(at + width + 1)].join(" ")
}
