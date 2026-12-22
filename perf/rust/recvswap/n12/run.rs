pub const SOURCES_INT: i64 = 10;
pub const SOURCES_STRING: i64 = 10;

pub fn run_int() {
    let mut root = crate::tree::build(9);
    crate::u0000::d0(&mut root);
    crate::u0001::d1(&mut root);
    crate::u0002::d2(&mut root);
    crate::readout::readout(&root);
}

pub fn run_string() {
    let mut root = crate::tree::s_build(9);
    crate::u0000::s_d0(&mut root);
    crate::u0001::s_d1(&mut root);
    crate::u0002::s_d2(&mut root);
    crate::readout::s_readout(&root);
}
