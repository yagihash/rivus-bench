use crate::bench::{source, source_string};
use crate::cursors::*;
use crate::u0000::*;
use crate::u0001::*;
use crate::u0002::*;

pub fn drive_part0() {
    use0(&mut C0 { data: vec![source(0), 1], pos: 0 });
    use1(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(1), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use2(&mut C2 { first: source(2), second: 1, state: 0 });
    use3(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(3), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use4(&mut C2 { first: source(4), second: 1, state: 0 });
    use5(&mut C0 { data: vec![source(5), 1], pos: 0 });
    use6(&mut C2 { first: source(6), second: 1, state: 0 });
    use7(&mut C0 { data: vec![source(7), 1], pos: 0 });
    use8(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(8), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use9(&mut C0 { data: vec![source(9), 1], pos: 0 });
    use10(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(10), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use11(&mut C2 { first: source(11), second: 1, state: 0 });
}

pub fn drive() {
    drive_part0();
}

pub fn s_drive_part0() {
    s_use0(&mut S_C0 { data: vec![source_string(0), "a".to_string()], pos: 0 });
    s_use1(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(1), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use2(&mut S_C2 { first: source_string(2), second: "a".to_string(), state: 0 });
    s_use3(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(3), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use4(&mut S_C2 { first: source_string(4), second: "a".to_string(), state: 0 });
    s_use5(&mut S_C0 { data: vec![source_string(5), "a".to_string()], pos: 0 });
    s_use6(&mut S_C2 { first: source_string(6), second: "a".to_string(), state: 0 });
    s_use7(&mut S_C0 { data: vec![source_string(7), "a".to_string()], pos: 0 });
    s_use8(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(8), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use9(&mut S_C0 { data: vec![source_string(9), "a".to_string()], pos: 0 });
    s_use10(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(10), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use11(&mut S_C2 { first: source_string(11), second: "a".to_string(), state: 0 });
}

pub fn s_drive() {
    s_drive_part0();
}
