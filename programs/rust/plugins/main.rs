// A plugin registry of the programs: a name picks a factory, the plugin it builds is called through its trait object, a decorator wraps
// it, and an unknown name gets the default plugin.
use crate::effects::Effects;
use crate::plug::{Logged, Stamp};
use crate::reg::{setup, Registry};
use crate::types::{Cfg, Msg, Plugin, Shared};
use std::cell::RefCell;
use std::rc::Rc;

/// open builds the plugin of a name and wraps it in the logging decorator, which tags its lines with the name.
fn open(e: &Shared, r: &Registry, name: &str, c: &Cfg) -> Box<dyn Plugin> {
    
    let inner = r.open(name, c);
    let mut l = Logged::new(inner, e.clone());
    l.tag = name.to_string();
    Box::new(l)
}

fn cfg() -> Cfg {
    
    Cfg::new(&source_string_at("s-path"), &source_string_at("s-addr"))
}

fn payload() -> Msg {
    
    Msg { text: source_string_at("s-data"), n: source_at("s-n") }
}

/// send gives a message to a plugin.
fn send(pl: &mut dyn Plugin, m: &Msg) {
    
    pl.send(m);
}

fn fresh() -> (Shared, Registry) {
    
    let e: Shared = Rc::new(RefCell::new(Effects::new()));
    let r = setup(&e);
    (e, r)
}

/// plug_file opens the file plugin with the configuration, and the db plugin, and sends the payload to both.
pub fn plug_file() {
    
    let (e, r) = fresh();
    send(open(&e, &r, "file", &cfg()).as_mut(), &payload());
    send(open(&e, &r, "db", &Cfg::new("", "")).as_mut(), &payload());
}

/// plug_two builds two file plugins, only the second of which is sent to, and a net plugin that gets the configuration.
pub fn plug_two() {
    
    let (e, r) = fresh();
    open(&e, &r, "file", &cfg());
    send(open(&e, &r, "file", &Cfg::new("out.txt", "")).as_mut(), &payload());
    send(open(&e, &r, "net", &cfg()).as_mut(), &payload());
}

/// plug_default opens a name that nobody registered, so the default plugin is used, and stamps it; the net and db plugins get the payload.
pub fn plug_default() {
    
    let (e, r) = fresh();
    let u = open(&e, &r, &source_string_at("s-name"), &Cfg::new("", ""));
    send(&mut Stamp::new(u, "hidden"), &payload());
    send(open(&e, &r, "net", &Cfg::new("", "10.0.0.9")).as_mut(), &payload());
    send(open(&e, &r, "db", &Cfg::new("", "")).as_mut(), &payload());
}
