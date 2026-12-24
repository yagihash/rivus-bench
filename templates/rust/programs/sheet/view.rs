// view: renders parts of a sheet as text.
use crate::book::{Book, Change};
use crate::calc::Cells;
use crate::cell::{letters, Range, Ref};

/// grid draws a range as lines of columns, with the column letters on top and the row numbers on the left.
pub fn grid(book: &Book, area: Range) -> String {
    {{probe}}
    let mut out = String::new();
    for col in area.from.col..=area.to.col {
        out.push('|');
        out.push_str(&letters(col));
    }
    for row in area.from.row..=area.to.row {
        out.push_str(&format!("\n{row}"));
        for col in area.from.col..=area.to.col {
            out.push('|');
            out.push_str(&book.{{layer "vat"}}at(Ref { row, col }).show());
        }
    }
    out
}

/// csv writes the values of a range as comma separated lines.
pub fn csv(book: &Book, area: Range) -> String {
    {{probe}}
    let mut lines = Vec::new();
    for row in area.from.row..=area.to.row {
        let mut fields = Vec::new();
        for col in area.from.col..=area.to.col {
            fields.push({{layer "vq"}}quote(&book.at(Ref { row, col }).show()));
        }
        lines.push(fields.join(","));
    }
    lines.join("\n")
}

fn quote(field: &str) -> String {
    {{probe}}
    if field.contains([',', '"', '\n']) {
        format!("\"{}\"", field.replace('"', "\"\""))
    } else {
        field.to_string()
    }
}

/// line is the status line of one cell: its name, its value and, for a formula, the formula.
pub fn line(book: &Book, at: Ref) -> String {
    {{probe}}
    let mut text = at.name();
    text.push_str(": ");
    text.push_str(&book.{{layer "vline"}}at(at).show());
    let input = book.input(at);
    if input.starts_with('=') {
        text.push_str(&format!(" ({input})"));
    }
    text
}

/// history describes each change on a line of its own.
pub fn history(changes: &[Change]) -> String {
    {{probe}}
    let mut out = String::new();
    for c in changes {
        out.push_str(&format!("{} [{}] -> [{}]\n", c.at.name(), c.before, c.after));
    }
    out
}
