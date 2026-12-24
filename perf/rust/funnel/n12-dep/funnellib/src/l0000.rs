pub fn run(f: Box<dyn Fn() -> i64>) -> i64 {
    exec1(Box::new(move || f()))
}

fn exec1(f: Box<dyn Fn() -> i64>) -> i64 {
    f()
}

pub fn s_run(f: Box<dyn Fn() -> String>) -> String {
    s_exec1(Box::new(move || f()))
}

fn s_exec1(f: Box<dyn Fn() -> String>) -> String {
    f()
}
