// reg: the registry: factories in a Vec in the order they were registered, found by name, and the one that an unknown name gets.
use crate::plug::{DbPlug, FilePlug, NetPlug};
use crate::types::{Cfg, Factory, Plugin, Shared};

/// Entry is a name and the factory registered under it.
pub struct Entry {
    name: &'static str,
    build: Factory,
}

/// bind gives a concrete plugin type P, which the bound allows, to the registry as a plugin.
fn bind<P: Plugin + 'static>(x: P) -> Box<dyn Plugin> {
    {{probe}}
    Box::new({{layer "bind"}}x)
}

/// make calls a factory.
fn make(f: &Factory, c: &Cfg) -> Box<dyn Plugin> {
    {{probe}}
    {{layer "mk"}}f(c)
}

/// Registry holds the entries, and the default factory.
pub struct Registry {
    entries: Vec<Entry>,
    fallback: Factory,
}

impl Registry {
    pub fn new(fallback: Factory) -> Registry {
        {{probe}}
        Registry { entries: Vec::new(), fallback }
    }

    /// register adds a factory under a name.
    pub fn register(&mut self, name: &'static str, build: Factory) {
        {{probe}}
        self.entries.push(Entry { name, build });
    }

    /// open builds the plugin of a name, or the default one when no factory has that name.
    pub fn open(&self, name: &str, c: &Cfg) -> Box<dyn Plugin> {
        {{probe}}
        for e in self.entries.iter() {
            if e.name == name {
                return make(&e.build, c);
            }
        }
        make(&self.fallback, c)
    }
}

/// setup registers the factories of the three kinds of plugin, and the default that an unknown name gets.
pub fn setup(out: &Shared) -> Registry {
    {{probe}}
    let o = out.clone();
    let default: Factory = Box::new(move |_c: &Cfg| {
        {{probe}}
        bind(FilePlug::new(o.clone(), &Cfg::new("default.log", "")))
    });
    let mut r = Registry::new(default);
    let o = out.clone();
    let file: Factory = Box::new(move |c: &Cfg| {
        {{probe}}
        bind(FilePlug::new(o.clone(), c))
    });
    r.register("file", file);
    let o = out.clone();
    let net: Factory = Box::new(move |c: &Cfg| {
        {{probe}}
        bind(NetPlug::new(o.clone(), c))
    });
    r.register("net", net);
    let o = out.clone();
    let db: Factory = Box::new(move |_c: &Cfg| {
        {{probe}}
        bind(DbPlug::new(o.clone()))
    });
    r.register("db", db);
    r
}
