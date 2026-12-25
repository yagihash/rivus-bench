use crate::bench::{source, source_string};
use crate::cursors::*;
use crate::u0000::*;
use crate::u0001::*;
use crate::u0002::*;

pub fn drive_part0() {
    use0(&mut C0 { data: vec![source(0), 1], pos: 0 });
    use1(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(1), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use2(&mut C2 { first: source(2), second: 1, state: 0 });
    use3(&mut C3 { ring: vec![1, source(3)], head: 1, step: 0 });
    use4(&mut C4 { rev: vec![1, source(4)], pos: 2 });
    use5(&mut C5 { front: Vec::new(), back: vec![source(5), 1], cur: 0 });
    use6(&mut C6 { even: vec![source(6)], odd: vec![1], pos: 0 });
    use7(&mut C7 { data: vec![1, source(7)], order: vec![1, 0], pos: 0 });
    use8(&mut C8 { chunks: vec![vec![source(8)], vec![1]], chunk: 0, off: 0 });
    use9(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(9), next: Some(Box::new(Node1 { val: 1, next: None })) })) });
    use10(&mut C2 { first: source(10), second: 1, state: 0 });
    use11(&mut C3 { ring: vec![1, source(11)], head: 1, step: 0 });
}

pub fn drive() {
    drive_part0();
}

pub fn s_drive_part0() {
    s_use0(&mut S_C0 { data: vec![source_string(0), "a".to_string()], pos: 0 });
    s_use1(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(1), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use2(&mut S_C2 { first: source_string(2), second: "a".to_string(), state: 0 });
    s_use3(&mut S_C3 { ring: vec!["a".to_string(), source_string(3)], head: 1, step: 0 });
    s_use4(&mut S_C4 { rev: vec!["a".to_string(), source_string(4)], pos: 2 });
    s_use5(&mut S_C5 { front: Vec::new(), back: vec![source_string(5), "a".to_string()], cur: String::new() });
    s_use6(&mut S_C6 { even: vec![source_string(6)], odd: vec!["a".to_string()], pos: 0 });
    s_use7(&mut S_C7 { data: vec!["a".to_string(), source_string(7)], order: vec![1, 0], pos: 0 });
    s_use8(&mut S_C8 { chunks: vec![vec![source_string(8)], vec!["a".to_string()]], chunk: 0, off: 0 });
    s_use9(&mut S_C1 { cur: None, rest: Some(Box::new(S_Node1 { val: source_string(9), next: Some(Box::new(S_Node1 { val: "a".to_string(), next: None })) })) });
    s_use10(&mut S_C2 { first: source_string(10), second: "a".to_string(), state: 0 });
    s_use11(&mut S_C3 { ring: vec!["a".to_string(), source_string(11)], head: 1, step: 0 });
}

pub fn s_drive() {
    s_drive_part0();
}
