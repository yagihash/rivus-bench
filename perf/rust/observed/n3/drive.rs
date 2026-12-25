use crate::u0000::*;

pub fn drive_part0() {
    column0();
    column1();
    column2();
}

pub fn drive() {
    drive_part0();
}

pub fn s_drive_part0() {
    s_column0();
    s_column1();
    s_column2();
}

pub fn s_drive() {
    s_drive_part0();
}
