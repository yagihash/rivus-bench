#[macro_export]
#[collapse_debuginfo(external)]
macro_rules! from_crate {
    ($f:path, $n:expr) => {
        $f($n)
    };
}
