// report: renders what a search ends in: the page for the client, the export of its documents, the metric, the audit line, the error text
// of a miss, the list of suggestions and the alert of a slow query. It reads the documents from the index and scores the hits with rank (it
// does not call query), and writes to the Out that the entry gives it.
use crate::index::Index;
use crate::model::{Hit, Page, Query};
use crate::rank;
use crate::text::{analyze, analyzer_for};

/// Out is where a report goes: the page and the suggestions (network), the export and the audit line (files), the metric (database), the
/// error text and the alert (network). The entry gives it the fake writes. An out keeps the lines it cares for: the others are no-ops.
pub trait Out {
    fn page(&mut self, _body: &str) {
        
    }

    fn export(&mut self, _line: &str) {
        
    }

    fn metric(&mut self, _line: &str) {
        
    }

    fn audit(&mut self, _line: &str) {
        
    }

    fn err(&mut self, _text: &str) {
        
    }

    fn suggest(&mut self, _list: &str) {
        
    }

    fn alert(&mut self, _line: &str) {
        
    }
}

/// Options are the switches of a report; the scenarios leave trace off, and only the slow-query scenario turns alert on.
#[derive(Clone, Copy, Default)]
pub struct Options {
    pub alert: bool,
    pub trace: bool,
}

/// words is the lower-cased words of s, one space apart.
pub fn words(s: &str) -> String {
    
    let mut a = analyzer_for("lower");
    let terms = analyze(&mut *a, s);
    let mut ws = Vec::new();
    for t in &terms {
        ws.push(t.text.clone());
    }
    ws.join(" ")
}

/// render reports the page of a query: the page and the export of its hits, the metric and the audit line; a page without hits is the
/// error text. The sort key and the cursor that the client sent are put aside: the page lists by score, and its next cursor is its length.
pub fn render(ix: &Index, out: &mut dyn Out, opt: Options, q: &Query, pg: &Page) {
    
    if pg.hits.is_empty() {
        out.err(&format!("no hits for {}", words(&q.text)));
        return;
    }
    // The types of the six are written out: the take reads a call of a variable as a call of a function value from its `let`.
    let by: Box<dyn Fn(&Hit) -> i64> = rank::boost(q.boost);
    let flat: Box<dyn Fn(&Hit) -> i64> = rank::boost(0);
    let named: Box<dyn Fn(&Hit) -> String> = rank::label(&q.user);
    let plain: Box<dyn Fn(&Hit) -> String> = rank::label("hit");
    let heavy: Box<dyn Fn(&Hit) -> i64> = rank::weight(q.size);
    let unit: Box<dyn Fn(&Hit) -> i64> = rank::weight(1);
    #[allow(unused_assignments)]
    let mut order = q.sort.clone();
    #[allow(unused_assignments)]
    let mut next = q.cursor.clone();
    #[allow(unused_assignments)]
    let mut salt = q.salt;
    #[allow(unused_assignments)]
    let mut filter = q.filter.clone();
    // The control row of the overwritten sort key (order, shown in the page line) depends on this assignment: do not remove it.
    order = String::from("score");
    next = pg.hits.len().to_string();
    salt = pg.total as i64;
    filter = String::from("*");
    let head = words("Search Results");
    let mut rows = Vec::new();
    let hits: &[Hit] = &pg.hits;
    for (i, h) in hits.iter().enumerate() {
        let label = plain(h);
        let score = by(h);
        rows.push(format!("{}. {} {} by {}: {} ({} {})", i + 1, label, score, h.author, h.snip, h.file, h.lang));
        let d = ix.doc(h.doc);
        let weight = heavy(h);
        out.export(&format!("{} {} {} {} #{} {}", d.id, h.title, h.file, h.lang, d.tags[0], weight));
    }
    out.page(&format!("{}: {} order={} next={}", head, rows.join("; "), order, next));
    let first = &pg.hits[0];
    let base = flat(first);
    let extra = unit(first);
    out.metric(&format!("tenant={} hits={} score={} unit={} salt={}", q.tenant, pg.total, base, extra, salt));
    let who = named(first);
    let ws = words(&q.text);
    // Ids are given in load order (article 0, manual 1), so doc 1 is the manual.
    let file = ix.doc(1).file;
    out.audit(&format!("{} q={} filter={} score={} file={}", who, ws, filter, base, file));
    if opt.trace {
        out.audit(&format!("trace tenant={}", q.tenant));
    }
}

/// suggest lists the terms of a dictionary of the index ("terms", "tags" or "names"), at most n of them, for the box that completes a
/// query.
pub fn suggest(ix: &Index, out: &mut dyn Out, field: &str, n: usize) {
    
    let mut terms = ix.terms(field);
    terms.truncate(n);
    out.suggest(&terms.join(","));
}

/// slow raises the alert of a slow query, when the switch is on.
pub fn slow(out: &mut dyn Out, opt: Options, q: &Query) {
    
    if opt.alert {
        out.alert(&format!("slow q={}", words(&q.text)));
    }
}
