// stage: a step of the pipeline, built from a closure, generic over what it carries.

/// Stage is a closure with a name, and the results it has given.
pub struct Stage<T: Clone> {
    name: String,
    f: Box<dyn Fn(T) -> T>,
    seen: Vec<T>,
}

impl<T: Clone> Stage<T> {
    pub fn new<F: Fn(T) -> T + 'static>(name: &str, f: F) -> Stage<T> {
        {{probe}}
        Stage { name: name.to_string(), f: Box::new(f), seen: Vec::new() }
    }

    /// run puts v through the stage and keeps the result.
    pub fn run(&mut self, v: T) -> T {
        {{probe}}
        let out = apply(&*self.f, v);
        self.seen.push(out.clone());
        out
    }

    /// last is the result of the latest run, and None before the first.
    pub fn last(&self) -> Option<T> {
        {{probe}}
        self.seen.last().cloned()
    }
}

/// apply calls the closure of a stage.
fn apply<T>(f: &dyn Fn(T) -> T, v: T) -> T {
    {{probe}}
    {{layer "step"}}f(v)
}

/// chain puts v through the stages in order.
pub fn chain<T: Clone>(mut v: T, stages: &mut [Stage<T>]) -> T {
    {{probe}}
    for s in stages.iter_mut() {
        v = s.{{layer "run"}}run(v);
    }
    v
}

/// Pair holds two values of different types.
pub struct Pair<K, V> {
    pub key: K,
    pub val: V,
}

/// zip makes a pair.
pub fn zip<K: Copy, V: Clone>(k: K, v: V) -> Pair<K, V> {
    {{probe}}
    Pair { key: k, val: v }
}
