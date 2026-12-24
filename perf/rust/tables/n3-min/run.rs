pub const SOURCES_INT: i64 = 4;
pub const SOURCES_STRING: i64 = 4;

pub fn run_int() {
    let cfg = crate::app::new_config();
    crate::u0000::u0(&cfg);
    crate::u0000::u1(&cfg);
    crate::u0000::u2(&cfg);
}

pub fn run_string() {
    let cfg = crate::app::s_new_config();
    crate::u0000::s_u0(&cfg);
    crate::u0000::s_u1(&cfg);
    crate::u0000::s_u2(&cfg);
}
