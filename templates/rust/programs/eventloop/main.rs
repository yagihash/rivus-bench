// The entry of the event loop (docs/G15-PLAN.md §1): a queue of events, a table of handlers wrapped by middleware, a session, effects.
use crate::dispatch::{run, Dispatch};
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_fs::Fs;
use crate::h_counter::{click, tick};
use crate::h_notes::{fallback, key, other};
use crate::mw::{count, guard, trim, Out};
use crate::queue::{Event, Queue};
use crate::session::Session;

/// session makes the session of a run: its id, and a config file with one line.
fn session() -> Session {
    {{probe}}
    let mut fs = Fs::new();
    fs.write_file("conf", &{{source "e-conf"}}source_string_at("e-conf"));
    Session::new({{source "e-id"}}source_at("e-id"), fs)
}

/// table registers the handlers: click and key go through middleware, key has a second handler, and other is a closure.
fn table() -> Dispatch {
    {{probe}}
    let mut t = Dispatch::new();
    t.on("click", count(guard(500, Box::new(click))));
    t.on("key", trim(Box::new(key)));
    t.on("key", Box::new(fallback));
    t.on("tick", Box::new(tick));
    let wrapped = |ev: &Event, s: &mut Session| -> Out {
        {{probe}}
        other(ev, s)
    };
    t.on("other", Box::new(wrapped));
    t
}

/// frame is the frame of an event kind, a number and a text.
fn frame(kind: i64, n: i64, text: &str) -> Frame {
    {{probe}}
    Frame { kind, n, text: text.to_string() }
}

// ev_click has a click, a key and a tick that carry sources; ev_other has a text that no other handler gets; ev_idle has a tick of no source.
pub fn ev_click() {
    {{probe}}
    let mut s = session();
    let mut c = Conn::new();
    c.push(frame(1, {{source "e-n"}}source_at("e-n"), ""));
    c.push(frame(2, 0, &{{source "e-text"}}source_string_at("e-text")));
    c.push(frame(3, {{source "e-tick"}}source_at("e-tick"), ""));
    run(Queue::new(c), &mut table(), &mut s);
}

pub fn ev_other() {
    {{probe}}
    let mut s = session();
    let mut c = Conn::new();
    c.push(frame(4, 0, &{{source "e-other"}}source_string_at("e-other")));
    c.push(frame(1, 3, ""));
    run(Queue::new(c), &mut table(), &mut s);
}

pub fn ev_idle() {
    {{probe}}
    let mut s = session();
    let mut c = Conn::new();
    c.push(frame(3, 1, ""));
    c.push(frame(2, 0, "quiet"));
    run(Queue::new(c), &mut table(), &mut s);
}
