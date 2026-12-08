// service: what the entry talks to is a trait object; new_service picks the one that saves, or the one that answers from its cache.
use crate::fakes_db::Row;
use crate::fakes_fs::Fs;
use crate::req_types::{Item, Request};
use crate::svc_repo::Repo;

/// Reply is what a service gives back to be answered.
pub struct Reply {
    pub status: i64,
    pub body: String,
    pub push: String,
}

/// Service is what the entry talks to.
pub trait Service {
    fn handle(&mut self, r: &Request) -> Reply;
}

struct Cache;

impl Service for Cache {
    fn handle(&mut self, r: &Request) -> Reply {
        {{probe}}
        Reply { status: 200, body: format!("cached {}", r.id), push: String::new() }
    }
}

struct Saver<'a> {
    repo: Repo<'a>,
    fs: &'a Fs,
    saved: &'a dyn Fn(&Row),
}

impl Service for Saver<'_> {
    fn handle(&mut self, r: &Request) -> Reply {
        {{probe}}
        let it = Item { note: self.fs.read_all("notes"), ..r.item.clone() };
        if let Some(row) = self.repo.find(r.id) {
            let total = self.repo.{{layer "upd"}}update(row, &it, self.saved);
            return Reply { status: 200, body: format!("updated {}", total), push: format!("upd:{}", it.name) };
        }
        self.repo.{{layer "add"}}add(r.id, &it, self.saved);
        let body = format!("created {} {}", r.id, class(&it.note));
        Reply { status: 201, body, push: format!("new:{}:{}", it.name, it.note) }
    }
}

/// new_service returns the service that saves, or the one that answers from its cache when cached is set.
pub fn new_service<'a>(repo: Repo<'a>, fs: &'a Fs, saved: &'a dyn Fn(&Row), cached: bool) -> Box<dyn Service + 'a> {
    {{probe}}
    if cached {
        Box::new(Cache)
    } else {
        Box::new(Saver { repo, fs, saved })
    }
}

/// class is the class of a note: the notes that the service knows get the same class as the others.
fn class(note: &str) -> &'static str {
    {{probe}}
    match note {
        "urgent" | "later" => "std",
        _ => "std",
    }
}
