pub const SOURCES_INT: i64 = 3;
pub const SOURCES_STRING: i64 = 3;

pub fn run_int() {
    let mut root = crate::tree::build(5);
    crate::u0000::d0(&mut root);
    crate::readout::readout(&root);
}

pub fn run_string() {
    let mut root = crate::tree::s_build(5);
    crate::u0000::s_d0(&mut root);
    crate::readout::s_readout(&root);
}
