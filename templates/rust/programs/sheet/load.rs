// load: reads the lines of a comma separated file as entries for the cells of a sheet.
use crate::cell::Ref;

/// split cuts a line into its fields. A field in double quotes may hold commas, and a doubled quote stands for one.
pub fn split(line: &str) -> Result<Vec<String>, String> {
    {{probe}}
    let mut fields = Vec::new();
    let mut field = String::new();
    let mut quoted = false;
    let mut chars = line.chars().peekable();
    while let Some(c) = chars.next() {
        match c {
            '"' if quoted && chars.peek() == Some(&'"') => {
                field.push('"');
                chars.next();
            }
            '"' => quoted = !quoted,
            ',' if !quoted => fields.push(std::mem::take(&mut field)),
            _ => field.push(c),
        }
    }
    if quoted {
        return Err(format!("open quote in {line}"));
    }
    fields.push(field);
    Ok(fields)
}

/// lines puts the fields of each line into a row of its own, from the cell at. It hands each field on with the name of its
/// cell, and the reason for a line that cannot be read.
pub fn lines(lines: &[String], at: Ref, mut each: impl FnMut(Result<(String, String), String>)) {
    {{probe}}
    for (row, line) in (0..).zip(lines) {
        match {{layer "lsplit"}}split(line) {
            Ok(fields) => {
                for (col, field) in (0..).zip(fields) {
                    let name = Ref { row: at.row + row, col: at.col + col }.name();
                    {{layer "lput"}}each(Ok((name, field)));
                }
            }
            Err(reason) => each(Err(reason)),
        }
    }
}
