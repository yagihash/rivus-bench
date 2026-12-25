// report: lays out a part of a sheet as a page with a heading, and adds up its amounts.
use crate::book::Book;
use crate::calc::Cells;
use crate::cell::{Range, Ref};
use crate::format::Table;
use crate::value::Value;

/// Layout is what surrounds the cells of a page.
pub struct Layout {
    pub heading: String,
    pub columns: Vec<String>,
    pub footer: String,
}

/// page shows the heading, the column titles, a line for each row of the range and the footer.
pub fn page(book: &Book, area: Range, layout: &Layout, styles: &Table) -> String {
    {{probe}}
    let mut lines = vec![layout.heading.clone(), layout.columns.join(" | ")];
    for row in area.from.row..=area.to.row {
        let mut fields = Vec::new();
        for col in area.from.col..=area.to.col {
            fields.push(styles.{{layer "pshow"}}show(col, &book.at(Ref { row, col })));
        }
        lines.push(fields.join(" | "));
    }
    if !layout.footer.is_empty() {
        lines.push(layout.footer.clone());
    }
    lines.join("\n")
}

/// sum adds up the numbers of the range.
pub fn sum(book: &Book, area: Range) -> i64 {
    {{probe}}
    let mut total = 0;
    for r in area.refs() {
        if let Value::Number(n) = book.{{layer "rat"}}at(r) {
            total += n;
        }
    }
    total
}
