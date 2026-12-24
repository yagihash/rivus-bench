// cell: the address of a cell and the range of cells.

/// Ref is the address of a cell: row and column, both from 1. Addresses order by row, then by column.
#[derive(Clone, Copy, Default, PartialEq, Eq, PartialOrd, Ord)]
pub struct Ref {
    pub row: usize,
    pub col: usize,
}

impl Ref {
    /// parse reads an address such as B3: one or two capital letters, then digits.
    pub fn parse(text: &str) -> Option<Ref> {
        {{probe}}
        let bytes = text.as_bytes();
        let mut col = 0;
        let mut i = 0;
        while i < bytes.len() && i < 3 && bytes[i].is_ascii_uppercase() {
            col = col * 26 + usize::from(bytes[i] - b'A') + 1;
            i += 1;
        }
        if i == 0 || i > 2 {
            return None;
        }
        match text[i..].parse() {
            Ok(row) if row >= 1 => Some(Ref { row, col }),
            _ => None,
        }
    }

    /// name is the address as it is written.
    pub fn name(&self) -> String {
        {{probe}}
        format!("{}{}", letters(self.col), self.row)
    }
}

/// letters is the name of a column.
pub fn letters(mut col: usize) -> String {
    {{probe}}
    let mut name = String::new();
    while col > 0 {
        col -= 1;
        name.insert(0, char::from(b'A' + (col % 26) as u8));
        col /= 26;
    }
    name
}

/// Range is the rectangle of cells between two corners.
#[derive(Clone, Copy)]
pub struct Range {
    pub from: Ref,
    pub to: Ref,
}

impl Range {
    /// refs lists the addresses of the range, row by row.
    pub fn refs(&self) -> Vec<Ref> {
        {{probe}}
        let mut refs = Vec::new();
        for row in self.from.row..=self.to.row {
            for col in self.from.col..=self.to.col {
                refs.push(Ref { row, col });
            }
        }
        refs
    }
}
