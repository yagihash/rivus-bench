// types: the data of the plugin registry: a message, a configuration, and what a plugin, a factory and the writes of the program are.
use std::cell::RefCell;
use std::rc::Rc;

/// Msg is what a plugin is sent: a text and a number.
pub struct Msg {
    pub text: String,
    pub n: i64,
}

/// Cfg is the configuration that a factory gets: a file path and a network address.
pub struct Cfg {
    pub path: String,
    pub addr: String,
}

impl Cfg {
    pub fn new(path: &str, addr: &str) -> Cfg {
        {{probe}}
        Cfg { path: path.to_string(), addr: addr.to_string() }
    }
}

/// Plugin takes messages; the file, net and db plugins and the decorators are plugins.
pub trait Plugin {
    fn send(&mut self, m: &Msg);
}

/// Factory builds a plugin from a configuration.
pub type Factory = Box<dyn Fn(&Cfg) -> Box<dyn Plugin>>;

/// Out is where the plugins put what they send: the effects give it the fake writes.
pub trait Out {
    fn file(&mut self, path: &str, text: &str);
    fn net(&mut self, addr: &str, text: &str);
    fn db(&mut self, n: i64, text: &str);
    fn log(&mut self, line: &str);
}

/// Shared is the Out that the plugins of a run all hold.
pub type Shared = Rc<RefCell<dyn Out>>;
