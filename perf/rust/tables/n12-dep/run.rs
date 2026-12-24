pub const SOURCES_INT: i64 = 4;
pub const SOURCES_STRING: i64 = 4;

pub fn run_int() {
    let cfg = crate::app::new_config();
    crate::u0000::u0(&cfg);
    crate::u0000::u1(&cfg);
    crate::u0000::u2(&cfg);
    crate::u0000::u3(&cfg);
    crate::u0000::u4(&cfg);
    crate::u0001::u5(&cfg);
    crate::u0001::u6(&cfg);
    crate::u0001::u7(&cfg);
    crate::u0001::u8(&cfg);
    crate::u0001::u9(&cfg);
    crate::u0002::u10(&cfg);
    crate::u0002::u11(&cfg);
}

pub fn run_string() {
    let cfg = crate::app::s_new_config();
    crate::u0000::s_u0(&cfg);
    crate::u0000::s_u1(&cfg);
    crate::u0000::s_u2(&cfg);
    crate::u0000::s_u3(&cfg);
    crate::u0000::s_u4(&cfg);
    crate::u0001::s_u5(&cfg);
    crate::u0001::s_u6(&cfg);
    crate::u0001::s_u7(&cfg);
    crate::u0001::s_u8(&cfg);
    crate::u0001::s_u9(&cfg);
    crate::u0002::s_u10(&cfg);
    crate::u0002::s_u11(&cfg);
}
