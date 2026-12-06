pub const SOURCES_INT: i64 = 13;
pub const SOURCES_STRING: i64 = 13;

pub fn run_int() {
    crate::u0002::read(&crate::u0002::build());
}

pub fn run_string() {
    crate::u0002::s_read(&crate::u0002::s_build());
}
