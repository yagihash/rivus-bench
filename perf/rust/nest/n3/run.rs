pub const SOURCES_INT: i64 = 4;
pub const SOURCES_STRING: i64 = 4;

pub fn run_int() {
    crate::u0000::read(&crate::u0000::build());
}

pub fn run_string() {
    crate::u0000::s_read(&crate::u0000::s_build());
}
