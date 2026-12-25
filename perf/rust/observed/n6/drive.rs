use crate::u0000::*;

use crate::u0001::*;

pub fn drive_part0() {
    column0();
    column1();
    column2();
    column3();
    column4();
    column5();
}

pub fn drive() {
    drive_part0();
}

pub fn s_drive_part0() {
    s_column0();
    s_column1();
    s_column2();
    s_column3();
    s_column4();
    s_column5();
}

pub fn s_drive() {
    s_drive_part0();
}
