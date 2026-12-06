
pub trait Op {
    fn apply(&self, x: i64) -> i64;
}

pub trait S_Op {
    fn apply(&self, x: String) -> String;
}
