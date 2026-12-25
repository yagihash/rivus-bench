use crate::bench::{source, source_string};
use crate::cursors::*;
use crate::u0000::*;

pub fn drive_part0() {
    use0(&mut C0 { data: vec![source(0), 1], pos: 0 });
    use1(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(1), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use2(&mut C2 { first: source(2), second: 1, state: 0 });
}

pub fn drive() {
    drive_part0();
}

pub fn s_drive_part0() {
    s_use0(&mut S_C0 { data: vec![source_string(0), "a".to_string()], pos: 0 });
    s_use1(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(1), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use2(&mut S_C2 { first: source_string(2), second: "a".to_string(), state: 0 });
}

pub fn s_drive() {
    s_drive_part0();
}
