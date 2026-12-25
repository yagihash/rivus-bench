// history: what was typed into a sheet, so that an entry can be taken back and made again.
use crate::book::Book;
use crate::cell::Ref;

struct Edit {
    at: Ref,
    before: String,
    after: String,
}

/// History is a stack of the entries made and a stack of the entries taken back.
pub struct History {
    done: Vec<Edit>,
    undone: Vec<Edit>,
}

impl History {
    pub fn new() -> History {
        {{probe}}
        History { done: Vec::new(), undone: Vec::new() }
    }

    /// enter types into a cell and remembers what was there. A new entry drops the entries that were taken back.
    pub fn enter(&mut self, book: &mut Book, name: &str, input: &str) -> Result<(), String> {
        {{probe}}
        let at = Ref::parse(name).unwrap_or_default();
        let before = book.{{layer "hin"}}input(at).to_string();
        book.{{layer "hset"}}set(name, input)?;
        {{layer "hpush"}}self.done.push(Edit { at, before, after: input.to_string() });
        self.undone.clear();
        Ok(())
    }

    /// undo takes back the last entry.
    pub fn undo(&mut self, book: &mut Book) -> Result<(), String> {
        {{probe}}
        let Some(edit) = self.done.pop() else {
            return Ok(());
        };
        let restored = {{layer "hback"}}restore(book, edit.at, &edit.before);
        self.undone.push(edit);
        restored
    }

    /// redo makes again the last entry that was taken back.
    pub fn redo(&mut self, book: &mut Book) -> Result<(), String> {
        {{probe}}
        let Some(edit) = self.undone.pop() else {
            return Ok(());
        };
        let restored = restore(book, edit.at, &edit.after);
        self.done.push(edit);
        restored
    }

    /// describe lists the entries that can be taken back, the oldest first.
    pub fn describe(&self) -> String {
        {{probe}}
        let mut lines = Vec::new();
        for edit in &self.done {
            lines.push(format!("{}: [{}] -> [{}]", edit.at.name(), edit.before, edit.after));
        }
        lines.join("\n")
    }
}

fn restore(book: &mut Book, at: Ref, input: &str) -> Result<(), String> {
    {{probe}}
    if input.is_empty() {
        book.clear(at);
        return Ok(());
    }
    book.{{layer "hput"}}set(&at.name(), input)
}
