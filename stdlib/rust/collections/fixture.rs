use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source_string};

pub fn flow_iter_chain_elem() {
    let _a = p("fixture.rs:13:8 flow_iter_chain_elem");
    let s = source_string();
    let a = vec![s];
    let b = vec!["k".to_string()];
    let i = a.into_iter();
    let c = i.chain(b);
    let v: Vec<String> = c.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_chain_elem() {
    let _a = p("fixture.rs:25:8 ctrl_1_iter_chain_elem");
    let s = "c10".to_string();
    let a = vec![s];
    let b = vec!["k".to_string()];
    let i = a.into_iter();
    let c = i.chain(b);
    let v: Vec<String> = c.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_chain_other() {
    let _a = p("fixture.rs:37:8 flow_iter_chain_other");
    let s = source_string();
    let a = vec!["k".to_string()];
    let b = vec![s];
    let i = a.into_iter();
    let c = i.chain(b);
    let v: Vec<String> = c.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_chain_other() {
    let _a = p("fixture.rs:49:8 ctrl_1_iter_chain_other");
    let s = "c10".to_string();
    let a = vec!["k".to_string()];
    let b = vec![s];
    let i = a.into_iter();
    let c = i.chain(b);
    let v: Vec<String> = c.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_take_elem() {
    let _a = p("fixture.rs:61:8 flow_iter_take_elem");
    let s = source_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let a = i.take(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_take_elem() {
    let _a = p("fixture.rs:72:8 ctrl_1_iter_take_elem");
    let s = "c10".to_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let a = i.take(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_take_other() {
    let _a = p("fixture.rs:83:8 flow_iter_take_other");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let a = i.take(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_take_other() {
    let _a = p("fixture.rs:94:8 ctrl_1_iter_take_other");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let a = i.take(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_skip_elem() {
    let _a = p("fixture.rs:105:8 flow_iter_skip_elem");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let a = i.skip(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_skip_elem() {
    let _a = p("fixture.rs:116:8 ctrl_1_iter_skip_elem");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let a = i.skip(1);
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_rev_elem() {
    let _a = p("fixture.rs:127:8 flow_iter_rev_elem");
    let s = source_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let a = i.rev();
    let v: Vec<String> = a.collect();
    let r = v[1].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_rev_elem() {
    let _a = p("fixture.rs:138:8 ctrl_1_iter_rev_elem");
    let s = "c10".to_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let a = i.rev();
    let v: Vec<String> = a.collect();
    let r = v[1].clone();
    sink_string(r);
}

pub fn flow_iter_cloned_elem() {
    let _a = p("fixture.rs:149:8 flow_iter_cloned_elem");
    let s = source_string();
    let xs = vec![s];
    let i = xs.iter();
    let a = i.cloned();
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_cloned_elem() {
    let _a = p("fixture.rs:160:8 ctrl_1_iter_cloned_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.iter();
    let a = i.cloned();
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_flatten_elem() {
    let _a = p("fixture.rs:171:8 flow_iter_flatten_elem");
    let s = source_string();
    let xs = vec![vec![s]];
    let i = xs.into_iter();
    let a = i.flatten();
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_flatten_elem() {
    let _a = p("fixture.rs:182:8 ctrl_1_iter_flatten_elem");
    let s = "c10".to_string();
    let xs = vec![vec![s]];
    let i = xs.into_iter();
    let a = i.flatten();
    let v: Vec<String> = a.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_last_elem() {
    let _a = p("fixture.rs:193:8 flow_iter_last_elem");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let o = i.last();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_last_elem() {
    let _a = p("fixture.rs:203:8 ctrl_1_iter_last_elem");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let o = i.last();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_min_elem() {
    let _a = p("fixture.rs:213:8 flow_iter_min_elem");
    let s = source_string();
    let xs = vec!["z".to_string(), s];
    let i = xs.into_iter();
    let o = i.min();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_min_elem() {
    let _a = p("fixture.rs:223:8 ctrl_1_iter_min_elem");
    let s = "c10".to_string();
    let xs = vec!["z".to_string(), s];
    let i = xs.into_iter();
    let o = i.min();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_min_other() {
    let _a = p("fixture.rs:233:8 flow_iter_min_other");
    let s = source_string();
    let xs = vec!["a".to_string(), s];
    let i = xs.into_iter();
    let o = i.min();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_min_other() {
    let _a = p("fixture.rs:243:8 ctrl_1_iter_min_other");
    let s = "c10".to_string();
    let xs = vec!["a".to_string(), s];
    let i = xs.into_iter();
    let o = i.min();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_max_elem() {
    let _a = p("fixture.rs:253:8 flow_iter_max_elem");
    let s = source_string();
    let xs = vec!["a".to_string(), s];
    let i = xs.into_iter();
    let o = i.max();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_max_elem() {
    let _a = p("fixture.rs:263:8 ctrl_1_iter_max_elem");
    let s = "c10".to_string();
    let xs = vec!["a".to_string(), s];
    let i = xs.into_iter();
    let o = i.max();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_last_len() {
    let _a = p("fixture.rs:273:8 flow_iter_last_len");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let o = i.last();
    let e = o.unwrap_or_default();
    let n = e.len() as i64;
    sink(n);
}

pub fn ctrl_1_iter_last_len() {
    let _a = p("fixture.rs:284:8 ctrl_1_iter_last_len");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let o = i.last();
    let e = o.unwrap_or_default();
    let n = e.len() as i64;
    sink(n);
}

pub fn flow_iter_count_elem() {
    let _a = p("fixture.rs:295:8 flow_iter_count_elem");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let n = i.count() as i64;
    sink(n);
}

pub fn ctrl_1_iter_count_elem() {
    let _a = p("fixture.rs:304:8 ctrl_1_iter_count_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let n = i.count() as i64;
    sink(n);
}

pub fn flow_iter_map_pass() {
    let _a = p("fixture.rs:313:8 flow_iter_map_pass");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|e| {
    let _a = p("fixture.rs:318:19 flow_iter_map_pass.cl");
    e
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_map_pass() {
    let _a = p("fixture.rs:327:8 ctrl_1_iter_map_pass");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|e| {
    let _a = p("fixture.rs:332:19 ctrl_1_iter_map_pass.cl");
    e
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_map_mod() {
    let _a = p("fixture.rs:341:8 flow_iter_map_mod");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|e| {
    let _a = p("fixture.rs:346:19 flow_iter_map_mod.cl");
    e.to_uppercase()
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_map_mod() {
    let _a = p("fixture.rs:355:8 ctrl_1_iter_map_mod");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|e| {
    let _a = p("fixture.rs:360:19 ctrl_1_iter_map_mod.cl");
    e.to_uppercase()
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_map_const() {
    let _a = p("fixture.rs:369:8 flow_iter_map_const");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|_| {
    let _a = p("fixture.rs:374:19 flow_iter_map_const.cl");
    "k".to_string()
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_iter_map_const() {
    let _a = p("fixture.rs:383:8 ctrl_1_iter_map_const");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.map(|_| {
    let _a = p("fixture.rs:388:19 ctrl_1_iter_map_const.cl");
    "k".to_string()
    });
    let v: Vec<String> = m.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_iter_filter_pass() {
    let _a = p("fixture.rs:397:8 flow_iter_filter_pass");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:402:22 flow_iter_filter_pass.cl");
    e.as_str() != "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_filter_pass() {
    let _a = p("fixture.rs:413:8 ctrl_1_iter_filter_pass");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:418:22 ctrl_1_iter_filter_pass.cl");
    e.as_str() != "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_filter_const() {
    let _a = p("fixture.rs:429:8 flow_iter_filter_const");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:434:22 flow_iter_filter_const.cl");
    false
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_filter_const() {
    let _a = p("fixture.rs:445:8 ctrl_1_iter_filter_const");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:450:22 ctrl_1_iter_filter_const.cl");
    false
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_fold_elem() {
    let _a = p("fixture.rs:461:8 flow_iter_fold_elem");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let z = String::new();
    let r = i.fold(z, |acc, e| {
    let _a = p("fixture.rs:467:23 flow_iter_fold_elem.cl");
    acc + &e
    });
    sink_string(r);
}

pub fn ctrl_1_iter_fold_elem() {
    let _a = p("fixture.rs:474:8 ctrl_1_iter_fold_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let z = String::new();
    let r = i.fold(z, |acc, e| {
    let _a = p("fixture.rs:480:23 ctrl_1_iter_fold_elem.cl");
    acc + &e
    });
    sink_string(r);
}

pub fn flow_iter_fold_const() {
    let _a = p("fixture.rs:487:8 flow_iter_fold_const");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let z = String::new();
    let r = i.fold(z, |acc, _| {
    let _a = p("fixture.rs:493:23 flow_iter_fold_const.cl");
    acc
    });
    sink_string(r);
}

pub fn ctrl_1_iter_fold_const() {
    let _a = p("fixture.rs:500:8 ctrl_1_iter_fold_const");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let z = String::new();
    let r = i.fold(z, |acc, _| {
    let _a = p("fixture.rs:506:23 ctrl_1_iter_fold_const.cl");
    acc
    });
    sink_string(r);
}

pub fn flow_iter_for_each_mod() {
    let _a = p("fixture.rs:513:8 flow_iter_for_each_mod");
    let s = source_string();
    let xs = vec![s];
    let mut got = String::new();
    let i = xs.iter();
    i.for_each(|e| {
    let _a = p("fixture.rs:519:16 flow_iter_for_each_mod.cl");
    got = e.clone();
    });
    sink_string(got);
}

pub fn ctrl_1_iter_for_each_mod() {
    let _a = p("fixture.rs:526:8 ctrl_1_iter_for_each_mod");
    let s = "c10".to_string();
    let xs = vec![s];
    let mut got = String::new();
    let i = xs.iter();
    i.for_each(|e| {
    let _a = p("fixture.rs:532:16 ctrl_1_iter_for_each_mod.cl");
    got = e.clone();
    });
    sink_string(got);
}

pub fn flow_iter_for_each_const() {
    let _a = p("fixture.rs:539:8 flow_iter_for_each_const");
    let s = source_string();
    let xs = vec![s];
    let got = String::new();
    let i = xs.iter();
    i.for_each(|_| {
    let _a = p("fixture.rs:545:16 flow_iter_for_each_const.cl");
    let _n = 1;
    });
    sink_string(got);
}

pub fn ctrl_1_iter_for_each_const() {
    let _a = p("fixture.rs:552:8 ctrl_1_iter_for_each_const");
    let s = "c10".to_string();
    let xs = vec![s];
    let got = String::new();
    let i = xs.iter();
    i.for_each(|_| {
    let _a = p("fixture.rs:558:16 ctrl_1_iter_for_each_const.cl");
    let _n = 1;
    });
    sink_string(got);
}

pub fn flow_iter_take_while_pass() {
    let _a = p("fixture.rs:565:8 flow_iter_take_while_pass");
    let s = source_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let m = i.take_while(|e| {
    let _a = p("fixture.rs:570:26 flow_iter_take_while_pass.cl");
    e.as_str() != "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_take_while_pass() {
    let _a = p("fixture.rs:581:8 ctrl_1_iter_take_while_pass");
    let s = "c10".to_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let m = i.take_while(|e| {
    let _a = p("fixture.rs:586:26 ctrl_1_iter_take_while_pass.cl");
    e.as_str() != "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_take_while_const() {
    let _a = p("fixture.rs:597:8 flow_iter_take_while_const");
    let s = source_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let m = i.take_while(|e| {
    let _a = p("fixture.rs:602:26 flow_iter_take_while_const.cl");
    false
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_take_while_const() {
    let _a = p("fixture.rs:613:8 ctrl_1_iter_take_while_const");
    let s = "c10".to_string();
    let xs = vec![s, "k".to_string()];
    let i = xs.into_iter();
    let m = i.take_while(|e| {
    let _a = p("fixture.rs:618:26 ctrl_1_iter_take_while_const.cl");
    false
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_skip_while_pass() {
    let _a = p("fixture.rs:629:8 flow_iter_skip_while_pass");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.skip_while(|e| {
    let _a = p("fixture.rs:634:26 flow_iter_skip_while_pass.cl");
    e.as_str() == "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_skip_while_pass() {
    let _a = p("fixture.rs:645:8 ctrl_1_iter_skip_while_pass");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let i = xs.into_iter();
    let m = i.skip_while(|e| {
    let _a = p("fixture.rs:650:26 ctrl_1_iter_skip_while_pass.cl");
    e.as_str() == "k"
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_filter_map_pass() {
    let _a = p("fixture.rs:661:8 flow_iter_filter_map_pass");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter_map(|e| {
    let _a = p("fixture.rs:666:26 flow_iter_filter_map_pass.cl");
    Some(e)
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_filter_map_pass() {
    let _a = p("fixture.rs:677:8 ctrl_1_iter_filter_map_pass");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter_map(|e| {
    let _a = p("fixture.rs:682:26 ctrl_1_iter_filter_map_pass.cl");
    Some(e)
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_filter_map_const() {
    let _a = p("fixture.rs:693:8 flow_iter_filter_map_const");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter_map(|e| {
    let _a = p("fixture.rs:698:26 flow_iter_filter_map_const.cl");
    None::<String>
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_filter_map_const() {
    let _a = p("fixture.rs:709:8 ctrl_1_iter_filter_map_const");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter_map(|e| {
    let _a = p("fixture.rs:714:26 ctrl_1_iter_filter_map_const.cl");
    None::<String>
    });
    let v: Vec<String> = m.collect();
    let mut j = v.into_iter();
    let o = j.next();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_filter_count() {
    let _a = p("fixture.rs:725:8 flow_iter_filter_count");
    let s = source_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:730:22 flow_iter_filter_count.cl");
    e.len() > 4
    });
    let n = m.count() as i64;
    sink(n);
}

pub fn ctrl_1_iter_filter_count() {
    let _a = p("fixture.rs:738:8 ctrl_1_iter_filter_count");
    let s = "c10".to_string();
    let xs = vec![s];
    let i = xs.into_iter();
    let m = i.filter(|e| {
    let _a = p("fixture.rs:743:22 ctrl_1_iter_filter_count.cl");
    e.len() > 4
    });
    let n = m.count() as i64;
    sink(n);
}

pub fn flow_vec_push_elem() {
    let _a = p("fixture.rs:751:8 flow_vec_push_elem");
    let s = source_string();
    let mut xs = Vec::new();
    xs.push(s);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_push_elem() {
    let _a = p("fixture.rs:760:8 ctrl_1_vec_push_elem");
    let s = "c10".to_string();
    let mut xs = Vec::new();
    xs.push(s);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_insert_elem() {
    let _a = p("fixture.rs:769:8 flow_vec_insert_elem");
    let s = source_string();
    let mut xs = vec!["a".to_string()];
    xs.insert(1, s);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_insert_elem() {
    let _a = p("fixture.rs:778:8 ctrl_1_vec_insert_elem");
    let s = "c10".to_string();
    let mut xs = vec!["a".to_string()];
    xs.insert(1, s);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_insert_other() {
    let _a = p("fixture.rs:787:8 flow_vec_insert_other");
    let s = source_string();
    let mut xs = vec![s];
    let a = "a".to_string();
    xs.insert(1, a);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_insert_other() {
    let _a = p("fixture.rs:797:8 ctrl_1_vec_insert_other");
    let s = "c10".to_string();
    let mut xs = vec![s];
    let a = "a".to_string();
    xs.insert(1, a);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_pop_elem() {
    let _a = p("fixture.rs:807:8 flow_vec_pop_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    let o = xs.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_vec_pop_elem() {
    let _a = p("fixture.rs:816:8 ctrl_1_vec_pop_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    let o = xs.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_vec_remove_elem() {
    let _a = p("fixture.rs:825:8 flow_vec_remove_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    let r = xs.remove(1);
    sink_string(r);
}

pub fn ctrl_1_vec_remove_elem() {
    let _a = p("fixture.rs:833:8 ctrl_1_vec_remove_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    let r = xs.remove(1);
    sink_string(r);
}

pub fn flow_vec_remove_other() {
    let _a = p("fixture.rs:841:8 flow_vec_remove_other");
    let s = source_string();
    let mut xs = vec![s, "k".to_string()];
    let r = xs.remove(1);
    sink_string(r);
}

pub fn ctrl_1_vec_remove_other() {
    let _a = p("fixture.rs:849:8 ctrl_1_vec_remove_other");
    let s = "c10".to_string();
    let mut xs = vec![s, "k".to_string()];
    let r = xs.remove(1);
    sink_string(r);
}

pub fn flow_vec_extend_elem() {
    let _a = p("fixture.rs:857:8 flow_vec_extend_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string()];
    let ys = vec![s];
    xs.extend(ys);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_extend_elem() {
    let _a = p("fixture.rs:867:8 ctrl_1_vec_extend_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string()];
    let ys = vec![s];
    xs.extend(ys);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_append_elem() {
    let _a = p("fixture.rs:877:8 flow_vec_append_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string()];
    let mut ys = vec![s];
    xs.append(&mut ys);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_append_elem() {
    let _a = p("fixture.rs:887:8 ctrl_1_vec_append_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string()];
    let mut ys = vec![s];
    xs.append(&mut ys);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_reverse_elem() {
    let _a = p("fixture.rs:897:8 flow_vec_reverse_elem");
    let s = source_string();
    let mut xs = vec![s, "k".to_string()];
    xs.reverse();
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_reverse_elem() {
    let _a = p("fixture.rs:906:8 ctrl_1_vec_reverse_elem");
    let s = "c10".to_string();
    let mut xs = vec![s, "k".to_string()];
    xs.reverse();
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_reverse_other() {
    let _a = p("fixture.rs:915:8 flow_vec_reverse_other");
    let s = source_string();
    let mut xs = vec![s, "k".to_string()];
    xs.reverse();
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_reverse_other() {
    let _a = p("fixture.rs:924:8 ctrl_1_vec_reverse_other");
    let s = "c10".to_string();
    let mut xs = vec![s, "k".to_string()];
    xs.reverse();
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_sort_elem() {
    let _a = p("fixture.rs:933:8 flow_vec_sort_elem");
    let s = source_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort();
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_sort_elem() {
    let _a = p("fixture.rs:942:8 ctrl_1_vec_sort_elem");
    let s = "c10".to_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort();
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_sort_other() {
    let _a = p("fixture.rs:951:8 flow_vec_sort_other");
    let s = source_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort();
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_sort_other() {
    let _a = p("fixture.rs:960:8 ctrl_1_vec_sort_other");
    let s = "c10".to_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort();
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_swap_elem() {
    let _a = p("fixture.rs:969:8 flow_vec_swap_elem");
    let s = source_string();
    let mut xs = vec![s, "k".to_string()];
    xs.swap(0, 1);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_swap_elem() {
    let _a = p("fixture.rs:978:8 ctrl_1_vec_swap_elem");
    let s = "c10".to_string();
    let mut xs = vec![s, "k".to_string()];
    xs.swap(0, 1);
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_truncate_elem() {
    let _a = p("fixture.rs:987:8 flow_vec_truncate_elem");
    let s = source_string();
    let mut xs = vec![s, "k".to_string()];
    xs.truncate(1);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_truncate_elem() {
    let _a = p("fixture.rs:996:8 ctrl_1_vec_truncate_elem");
    let s = "c10".to_string();
    let mut xs = vec![s, "k".to_string()];
    xs.truncate(1);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_truncate_other() {
    let _a = p("fixture.rs:1005:8 flow_vec_truncate_other");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    xs.truncate(1);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_truncate_other() {
    let _a = p("fixture.rs:1014:8 ctrl_1_vec_truncate_other");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    xs.truncate(1);
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_drain_elem() {
    let _a = p("fixture.rs:1023:8 flow_vec_drain_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    let d = xs.drain(1..);
    let v: Vec<String> = d.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_drain_elem() {
    let _a = p("fixture.rs:1033:8 ctrl_1_vec_drain_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    let d = xs.drain(1..);
    let v: Vec<String> = d.collect();
    let r = v[0].clone();
    sink_string(r);
}

pub fn flow_vec_split_off_elem() {
    let _a = p("fixture.rs:1043:8 flow_vec_split_off_elem");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    let ys = xs.split_off(1);
    let r = ys[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_split_off_elem() {
    let _a = p("fixture.rs:1052:8 ctrl_1_vec_split_off_elem");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    let ys = xs.split_off(1);
    let r = ys[0].clone();
    sink_string(r);
}

pub fn flow_vec_clone_elem() {
    let _a = p("fixture.rs:1061:8 flow_vec_clone_elem");
    let s = source_string();
    let xs = vec![s];
    let ys = xs.clone();
    let r = ys[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_clone_elem() {
    let _a = p("fixture.rs:1070:8 ctrl_1_vec_clone_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let ys = xs.clone();
    let r = ys[0].clone();
    sink_string(r);
}

pub fn flow_vec_first_elem() {
    let _a = p("fixture.rs:1079:8 flow_vec_first_elem");
    let s = source_string();
    let xs = vec![s];
    let o = xs.first();
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_first_elem() {
    let _a = p("fixture.rs:1089:8 ctrl_1_vec_first_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let o = xs.first();
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn flow_vec_get_elem() {
    let _a = p("fixture.rs:1099:8 flow_vec_get_elem");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let o = xs.get(1);
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_get_elem() {
    let _a = p("fixture.rs:1109:8 ctrl_1_vec_get_elem");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let o = xs.get(1);
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn flow_vec_join_elem() {
    let _a = p("fixture.rs:1119:8 flow_vec_join_elem");
    let s = source_string();
    let xs = vec![s, "k".to_string()];
    let r = xs.join(",");
    sink_string(r);
}

pub fn ctrl_1_vec_join_elem() {
    let _a = p("fixture.rs:1127:8 ctrl_1_vec_join_elem");
    let s = "c10".to_string();
    let xs = vec![s, "k".to_string()];
    let r = xs.join(",");
    sink_string(r);
}

pub fn flow_vec_contains_elem() {
    let _a = p("fixture.rs:1135:8 flow_vec_contains_elem");
    let s = source_string();
    let xs = vec![s];
    let k = "k".to_string();
    let ok = xs.contains(&k);
    let n = if ok { 1i64 } else { 0 };
    sink(n);
}

pub fn ctrl_1_vec_contains_elem() {
    let _a = p("fixture.rs:1145:8 ctrl_1_vec_contains_elem");
    let s = "c10".to_string();
    let xs = vec![s];
    let k = "k".to_string();
    let ok = xs.contains(&k);
    let n = if ok { 1i64 } else { 0 };
    sink(n);
}

pub fn flow_vec_sort_by_pass() {
    let _a = p("fixture.rs:1155:8 flow_vec_sort_by_pass");
    let s = source_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort_by(|a, b| {
    let _a = p("fixture.rs:1159:16 flow_vec_sort_by_pass.cl");
    let x = a.len();
    let y = b.len();
    x.cmp(&y)
    });
    let r = xs[1].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_sort_by_pass() {
    let _a = p("fixture.rs:1169:8 ctrl_1_vec_sort_by_pass");
    let s = "c10".to_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort_by(|a, b| {
    let _a = p("fixture.rs:1173:16 ctrl_1_vec_sort_by_pass.cl");
    let x = a.len();
    let y = b.len();
    x.cmp(&y)
    });
    let r = xs[1].clone();
    sink_string(r);
}

pub fn flow_vec_sort_by_const() {
    let _a = p("fixture.rs:1183:8 flow_vec_sort_by_const");
    let s = source_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort_by(|a, b| {
    let _a = p("fixture.rs:1187:16 flow_vec_sort_by_const.cl");
    std::cmp::Ordering::Equal
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_sort_by_const() {
    let _a = p("fixture.rs:1195:8 ctrl_1_vec_sort_by_const");
    let s = "c10".to_string();
    let mut xs = vec!["a".to_string(), s];
    xs.sort_by(|a, b| {
    let _a = p("fixture.rs:1199:16 ctrl_1_vec_sort_by_const.cl");
    std::cmp::Ordering::Equal
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_insert_val() {
    let _a = p("fixture.rs:1207:8 flow_hashmap_insert_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_insert_val() {
    let _a = p("fixture.rs:1216:8 ctrl_1_hashmap_insert_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_hashmap_insert_key() {
    let _a = p("fixture.rs:1225:8 flow_hashmap_insert_key");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let it = m.into_keys();
    let ks: Vec<String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_insert_key() {
    let _a = p("fixture.rs:1236:8 ctrl_1_hashmap_insert_key");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let it = m.into_keys();
    let ks: Vec<String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_insert_other() {
    let _a = p("fixture.rs:1247:8 flow_hashmap_insert_other");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    let r = m["j"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_insert_other() {
    let _a = p("fixture.rs:1258:8 ctrl_1_hashmap_insert_other");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    let r = m["j"].clone();
    sink_string(r);
}

pub fn flow_hashmap_get_val() {
    let _a = p("fixture.rs:1269:8 flow_hashmap_get_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let o = m.get("k");
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_get_val() {
    let _a = p("fixture.rs:1280:8 ctrl_1_hashmap_get_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let o = m.get("k");
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn flow_hashmap_remove_val() {
    let _a = p("fixture.rs:1291:8 flow_hashmap_remove_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let o = m.remove("k");
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_hashmap_remove_val() {
    let _a = p("fixture.rs:1301:8 ctrl_1_hashmap_remove_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let o = m.remove("k");
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_hashmap_entry_val() {
    let _a = p("fixture.rs:1311:8 flow_hashmap_entry_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let v = e.or_insert(s);
    let r = v.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_entry_val() {
    let _a = p("fixture.rs:1321:8 ctrl_1_hashmap_entry_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let v = e.or_insert(s);
    let r = v.clone();
    sink_string(r);
}

pub fn flow_hashmap_extend_val() {
    let _a = p("fixture.rs:1331:8 flow_hashmap_extend_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    let ps = vec![("k", s)];
    m.extend(ps);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_extend_val() {
    let _a = p("fixture.rs:1341:8 ctrl_1_hashmap_extend_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    let ps = vec![("k", s)];
    m.extend(ps);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_hashmap_clone_val() {
    let _a = p("fixture.rs:1351:8 flow_hashmap_clone_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let c = m.clone();
    let r = c["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_clone_val() {
    let _a = p("fixture.rs:1361:8 ctrl_1_hashmap_clone_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let c = m.clone();
    let r = c["k"].clone();
    sink_string(r);
}

pub fn flow_hashmap_clone_other() {
    let _a = p("fixture.rs:1371:8 flow_hashmap_clone_other");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    let c = m.clone();
    let r = c["j"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_clone_other() {
    let _a = p("fixture.rs:1383:8 ctrl_1_hashmap_clone_other");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    let c = m.clone();
    let r = c["j"].clone();
    sink_string(r);
}

pub fn flow_hashmap_values_val() {
    let _a = p("fixture.rs:1395:8 flow_hashmap_values_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_values_val() {
    let _a = p("fixture.rs:1406:8 ctrl_1_hashmap_values_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_values_key() {
    let _a = p("fixture.rs:1417:8 flow_hashmap_values_key");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    let v = "v".to_string();
    m.insert(s, v);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_values_key() {
    let _a = p("fixture.rs:1429:8 ctrl_1_hashmap_values_key");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    let v = "v".to_string();
    m.insert(s, v);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_keys_key() {
    let _a = p("fixture.rs:1441:8 flow_hashmap_keys_key");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let it = m.keys();
    let ks: Vec<&String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_keys_key() {
    let _a = p("fixture.rs:1452:8 ctrl_1_hashmap_keys_key");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let it = m.keys();
    let ks: Vec<&String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_keys_val() {
    let _a = p("fixture.rs:1463:8 flow_hashmap_keys_val");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let it = m.keys();
    let ks: Vec<&&str> = it.collect();
    let r = ks[0].to_string();
    sink_string(r);
}

pub fn ctrl_1_hashmap_keys_val() {
    let _a = p("fixture.rs:1474:8 ctrl_1_hashmap_keys_val");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let it = m.keys();
    let ks: Vec<&&str> = it.collect();
    let r = ks[0].to_string();
    sink_string(r);
}

pub fn flow_hashmap_contains_key_key() {
    let _a = p("fixture.rs:1485:8 flow_hashmap_contains_key_key");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let ok = m.contains_key("k");
    let n = if ok { 1i64 } else { 0 };
    sink(n);
}

pub fn ctrl_1_hashmap_contains_key_key() {
    let _a = p("fixture.rs:1495:8 ctrl_1_hashmap_contains_key_key");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert(s, "v");
    let ok = m.contains_key("k");
    let n = if ok { 1i64 } else { 0 };
    sink(n);
}

pub fn flow_btreemap_insert_val() {
    let _a = p("fixture.rs:1505:8 flow_btreemap_insert_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_insert_val() {
    let _a = p("fixture.rs:1514:8 ctrl_1_btreemap_insert_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_btreemap_insert_key() {
    let _a = p("fixture.rs:1523:8 flow_btreemap_insert_key");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert(s, "v");
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.0.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_insert_key() {
    let _a = p("fixture.rs:1534:8 ctrl_1_btreemap_insert_key");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert(s, "v");
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.0.clone();
    sink_string(r);
}

pub fn flow_btreemap_first_key_value_val() {
    let _a = p("fixture.rs:1545:8 flow_btreemap_first_key_value_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.1.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_first_key_value_val() {
    let _a = p("fixture.rs:1556:8 ctrl_1_btreemap_first_key_value_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.1.clone();
    sink_string(r);
}

pub fn flow_btreemap_first_key_value_other() {
    let _a = p("fixture.rs:1567:8 flow_btreemap_first_key_value_other");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    let v = "v".to_string();
    m.insert("a", v);
    m.insert("k", s);
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.1.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_first_key_value_other() {
    let _a = p("fixture.rs:1580:8 ctrl_1_btreemap_first_key_value_other");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    let v = "v".to_string();
    m.insert("a", v);
    m.insert("k", s);
    let o = m.first_key_value();
    let e = o.unwrap();
    let r = e.1.clone();
    sink_string(r);
}

pub fn flow_btreemap_pop_last_val() {
    let _a = p("fixture.rs:1593:8 flow_btreemap_pop_last_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.pop_last();
    let e = o.unwrap();
    let r = e.1;
    sink_string(r);
}

pub fn ctrl_1_btreemap_pop_last_val() {
    let _a = p("fixture.rs:1604:8 ctrl_1_btreemap_pop_last_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.pop_last();
    let e = o.unwrap();
    let r = e.1;
    sink_string(r);
}

pub fn flow_btreemap_remove_val() {
    let _a = p("fixture.rs:1615:8 flow_btreemap_remove_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.remove("k");
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_btreemap_remove_val() {
    let _a = p("fixture.rs:1625:8 ctrl_1_btreemap_remove_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let o = m.remove("k");
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_btreemap_entry_val() {
    let _a = p("fixture.rs:1635:8 flow_btreemap_entry_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let v = e.or_insert(s);
    let r = v.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_entry_val() {
    let _a = p("fixture.rs:1645:8 ctrl_1_btreemap_entry_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let v = e.or_insert(s);
    let r = v.clone();
    sink_string(r);
}

pub fn flow_btreemap_values_val() {
    let _a = p("fixture.rs:1655:8 flow_btreemap_values_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_values_val() {
    let _a = p("fixture.rs:1666:8 ctrl_1_btreemap_values_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let it = m.values();
    let vs: Vec<&String> = it.collect();
    let r = vs[0].clone();
    sink_string(r);
}

pub fn flow_btreemap_keys_key() {
    let _a = p("fixture.rs:1677:8 flow_btreemap_keys_key");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert(s, "v");
    let it = m.keys();
    let ks: Vec<&String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_keys_key() {
    let _a = p("fixture.rs:1688:8 ctrl_1_btreemap_keys_key");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert(s, "v");
    let it = m.keys();
    let ks: Vec<&String> = it.collect();
    let r = ks[0].clone();
    sink_string(r);
}

pub fn flow_btreemap_keys_val() {
    let _a = p("fixture.rs:1699:8 flow_btreemap_keys_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let it = m.keys();
    let ks: Vec<&&str> = it.collect();
    let r = ks[0].to_string();
    sink_string(r);
}

pub fn ctrl_1_btreemap_keys_val() {
    let _a = p("fixture.rs:1710:8 ctrl_1_btreemap_keys_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", s);
    let it = m.keys();
    let ks: Vec<&&str> = it.collect();
    let r = ks[0].to_string();
    sink_string(r);
}

pub fn flow_btreemap_append_val() {
    let _a = p("fixture.rs:1721:8 flow_btreemap_append_val");
    let s = source_string();
    let mut m = std::collections::BTreeMap::new();
    let v = "v".to_string();
    m.insert("a", v);
    let mut o = std::collections::BTreeMap::new();
    o.insert("k", s);
    m.append(&mut o);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_append_val() {
    let _a = p("fixture.rs:1734:8 ctrl_1_btreemap_append_val");
    let s = "c10".to_string();
    let mut m = std::collections::BTreeMap::new();
    let v = "v".to_string();
    m.insert("a", v);
    let mut o = std::collections::BTreeMap::new();
    o.insert("k", s);
    m.append(&mut o);
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_mvw_values_mut() {
    let _a = p("fixture.rs:1747:8 flow_mvw_values_mut");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vs = m.values_mut();
    for v in vs {
    v.f = s.clone();
    }
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_values_mut() {
    let _a = p("fixture.rs:1767:8 ctrl_1_mvw_values_mut");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vs = m.values_mut();
    for v in vs {
    v.f = s.clone();
    }
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_iter_mut_closure() {
    let _a = p("fixture.rs:1787:8 flow_mvw_iter_mut_closure");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let it = m.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:1800:17 flow_mvw_iter_mut_closure.cl");
    e.1.f = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_iter_mut_closure() {
    let _a = p("fixture.rs:1808:8 ctrl_1_mvw_iter_mut_closure");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let it = m.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:1821:17 ctrl_1_mvw_iter_mut_closure.cl");
    e.1.f = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_get_mut() {
    let _a = p("fixture.rs:1829:8 flow_mvw_get_mut");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.f = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_get_mut() {
    let _a = p("fixture.rs:1848:8 ctrl_1_mvw_get_mut");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.f = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_values_refcell() {
    let _a = p("fixture.rs:1867:8 flow_mvw_values_refcell");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    let c = std::cell::RefCell::new(t);
    m.insert("k", c);
    let vs = m.values();
    for v in vs {
    let mut b = v.borrow_mut();
    b.f = s.clone();
    }
    let c2 = &m["k"];
    let b2 = c2.borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_values_refcell() {
    let _a = p("fixture.rs:1891:8 ctrl_1_mvw_values_refcell");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    let c = std::cell::RefCell::new(t);
    m.insert("k", c);
    let vs = m.values();
    for v in vs {
    let mut b = v.borrow_mut();
    b.f = s.clone();
    }
    let c2 = &m["k"];
    let b2 = c2.borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn flow_mvw_values_mut_other_field() {
    let _a = p("fixture.rs:1915:8 flow_mvw_values_mut_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vs = m.values_mut();
    for v in vs {
    v.g = s.clone();
    }
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_values_mut_other_field() {
    let _a = p("fixture.rs:1935:8 ctrl_1_mvw_values_mut_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vs = m.values_mut();
    for v in vs {
    v.g = s.clone();
    }
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_iter_mut_closure_other_field() {
    let _a = p("fixture.rs:1955:8 flow_mvw_iter_mut_closure_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let it = m.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:1968:17 flow_mvw_iter_mut_closure_other_field.cl");
    e.1.g = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_iter_mut_closure_other_field() {
    let _a = p("fixture.rs:1976:8 ctrl_1_mvw_iter_mut_closure_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let it = m.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:1989:17 ctrl_1_mvw_iter_mut_closure_other_field.cl");
    e.1.g = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_get_mut_other_field() {
    let _a = p("fixture.rs:1997:8 flow_mvw_get_mut_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.g = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_get_mut_other_field() {
    let _a = p("fixture.rs:2016:8 ctrl_1_mvw_get_mut_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get_mut("k");
    let v = o.unwrap();
    v.g = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_values_refcell_other_field() {
    let _a = p("fixture.rs:2035:8 flow_mvw_values_refcell_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    let c = std::cell::RefCell::new(t);
    m.insert("k", c);
    let vs = m.values();
    for v in vs {
    let mut b = v.borrow_mut();
    b.g = s.clone();
    }
    let c2 = &m["k"];
    let b2 = c2.borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_values_refcell_other_field() {
    let _a = p("fixture.rs:2059:8 ctrl_1_mvw_values_refcell_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    let c = std::cell::RefCell::new(t);
    m.insert("k", c);
    let vs = m.values();
    for v in vs {
    let mut b = v.borrow_mut();
    b.g = s.clone();
    }
    let c2 = &m["k"];
    let b2 = c2.borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn flow_mvw_values_cloned_copy() {
    let _a = p("fixture.rs:2083:8 flow_mvw_values_cloned_copy");
    let s = source_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vi = m.values();
    let it = vi.cloned();
    let mut vs: Vec<T> = it.collect();
    vs[0].f = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_values_cloned_copy() {
    let _a = p("fixture.rs:2104:8 ctrl_1_mvw_values_cloned_copy");
    let s = "c10".to_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let vi = m.values();
    let it = vi.cloned();
    let mut vs: Vec<T> = it.collect();
    vs[0].f = s;
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_ew_iter_mut() {
    let _a = p("fixture.rs:2125:8 flow_ew_iter_mut");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in v.iter_mut() {
    e.f = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_iter_mut() {
    let _a = p("fixture.rs:2143:8 ctrl_1_ew_iter_mut");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in v.iter_mut() {
    e.f = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_iter_mut_other_field() {
    let _a = p("fixture.rs:2161:8 flow_ew_iter_mut_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in v.iter_mut() {
    e.g = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_iter_mut_other_field() {
    let _a = p("fixture.rs:2179:8 ctrl_1_ew_iter_mut_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in v.iter_mut() {
    e.g = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_for_mut_ref() {
    let _a = p("fixture.rs:2197:8 flow_ew_for_mut_ref");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in &mut v {
    e.f = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_for_mut_ref() {
    let _a = p("fixture.rs:2215:8 ctrl_1_ew_for_mut_ref");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in &mut v {
    e.f = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_for_mut_ref_other_field() {
    let _a = p("fixture.rs:2233:8 flow_ew_for_mut_ref_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in &mut v {
    e.g = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_for_mut_ref_other_field() {
    let _a = p("fixture.rs:2251:8 ctrl_1_ew_for_mut_ref_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    for e in &mut v {
    e.g = s.clone();
    }
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_iter_mut_for_each() {
    let _a = p("fixture.rs:2269:8 flow_ew_iter_mut_for_each");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let it = v.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:2281:17 flow_ew_iter_mut_for_each.cl");
    e.f = s.clone();
    });
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_iter_mut_for_each() {
    let _a = p("fixture.rs:2289:8 ctrl_1_ew_iter_mut_for_each");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let it = v.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:2301:17 ctrl_1_ew_iter_mut_for_each.cl");
    e.f = s.clone();
    });
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_iter_mut_for_each_other_field() {
    let _a = p("fixture.rs:2309:8 flow_ew_iter_mut_for_each_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let it = v.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:2321:17 flow_ew_iter_mut_for_each_other_field.cl");
    e.g = s.clone();
    });
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_iter_mut_for_each_other_field() {
    let _a = p("fixture.rs:2329:8 ctrl_1_ew_iter_mut_for_each_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let it = v.iter_mut();
    it.for_each(|e| {
    let _a = p("fixture.rs:2341:17 ctrl_1_ew_iter_mut_for_each_other_field.cl");
    e.g = s.clone();
    });
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_index() {
    let _a = p("fixture.rs:2349:8 flow_ew_index");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    v[0].f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_index() {
    let _a = p("fixture.rs:2365:8 ctrl_1_ew_index");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    v[0].f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_index_other_field() {
    let _a = p("fixture.rs:2381:8 flow_ew_index_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    v[0].g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_index_other_field() {
    let _a = p("fixture.rs:2397:8 ctrl_1_ew_index_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    v[0].g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_get_mut() {
    let _a = p("fixture.rs:2413:8 flow_ew_get_mut");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let o = v.get_mut(0);
    let e = o.unwrap();
    e.f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_get_mut() {
    let _a = p("fixture.rs:2431:8 ctrl_1_ew_get_mut");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let o = v.get_mut(0);
    let e = o.unwrap();
    e.f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_get_mut_other_field() {
    let _a = p("fixture.rs:2449:8 flow_ew_get_mut_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let o = v.get_mut(0);
    let e = o.unwrap();
    e.g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_get_mut_other_field() {
    let _a = p("fixture.rs:2467:8 ctrl_1_ew_get_mut_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut v = vec![t];
    let o = v.get_mut(0);
    let e = o.unwrap();
    e.g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_cloned_copy() {
    let _a = p("fixture.rs:2485:8 flow_ew_cloned_copy");
    let s = source_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let v = vec![t];
    let vi = v.iter();
    let ci = vi.cloned();
    let mut cs: Vec<T> = ci.collect();
    cs[0].f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_cloned_copy() {
    let _a = p("fixture.rs:2505:8 ctrl_1_ew_cloned_copy");
    let s = "c10".to_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let v = vec![t];
    let vi = v.iter();
    let ci = vi.cloned();
    let mut cs: Vec<T> = ci.collect();
    cs[0].f = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_cloned_copy_other_field() {
    let _a = p("fixture.rs:2525:8 flow_ew_cloned_copy_other_field");
    let s = source_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let v = vec![t];
    let vi = v.iter();
    let ci = vi.cloned();
    let mut cs: Vec<T> = ci.collect();
    cs[0].g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_cloned_copy_other_field() {
    let _a = p("fixture.rs:2545:8 ctrl_1_ew_cloned_copy_other_field");
    let s = "c10".to_string();
    #[derive(Clone)]
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let v = vec![t];
    let vi = v.iter();
    let ci = vi.cloned();
    let mut cs: Vec<T> = ci.collect();
    cs[0].g = s;
    let r = v[0].f.clone();
    sink_string(r);
}

pub fn flow_ew_refcell() {
    let _a = p("fixture.rs:2565:8 flow_ew_refcell");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let c = std::cell::RefCell::new(t);
    let v = vec![std::rc::Rc::new(c)];
    for e in v.iter() {
    let mut b = e.borrow_mut();
    b.f = s.clone();
    }
    let b2 = v[0].borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_refcell() {
    let _a = p("fixture.rs:2586:8 ctrl_1_ew_refcell");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let c = std::cell::RefCell::new(t);
    let v = vec![std::rc::Rc::new(c)];
    for e in v.iter() {
    let mut b = e.borrow_mut();
    b.f = s.clone();
    }
    let b2 = v[0].borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn flow_ew_refcell_other_field() {
    let _a = p("fixture.rs:2607:8 flow_ew_refcell_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let c = std::cell::RefCell::new(t);
    let v = vec![std::rc::Rc::new(c)];
    for e in v.iter() {
    let mut b = e.borrow_mut();
    b.g = s.clone();
    }
    let b2 = v[0].borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn ctrl_1_ew_refcell_other_field() {
    let _a = p("fixture.rs:2628:8 ctrl_1_ew_refcell_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let c = std::cell::RefCell::new(t);
    let v = vec![std::rc::Rc::new(c)];
    for e in v.iter() {
    let mut b = e.borrow_mut();
    b.g = s.clone();
    }
    let b2 = v[0].borrow();
    let r = b2.f.clone();
    sink_string(r);
}

pub fn flow_mvw_entry_and_modify() {
    let _a = p("fixture.rs:2649:8 flow_mvw_entry_and_modify");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let k = "k";
    let en = m.entry(k);
    en.and_modify(|e| {
    let _a = p("fixture.rs:2663:19 flow_mvw_entry_and_modify.cl");
    e.f = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_entry_and_modify() {
    let _a = p("fixture.rs:2671:8 ctrl_1_mvw_entry_and_modify");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let k = "k";
    let en = m.entry(k);
    en.and_modify(|e| {
    let _a = p("fixture.rs:2685:19 ctrl_1_mvw_entry_and_modify.cl");
    e.f = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_mvw_entry_and_modify_other_field() {
    let _a = p("fixture.rs:2693:8 flow_mvw_entry_and_modify_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let k = "k";
    let en = m.entry(k);
    en.and_modify(|e| {
    let _a = p("fixture.rs:2707:19 flow_mvw_entry_and_modify_other_field.cl");
    e.g = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn ctrl_1_mvw_entry_and_modify_other_field() {
    let _a = p("fixture.rs:2715:8 ctrl_1_mvw_entry_and_modify_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let f0 = String::new();
    let g0 = String::new();
    let t = T { f: f0, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let k = "k";
    let en = m.entry(k);
    en.and_modify(|e| {
    let _a = p("fixture.rs:2729:19 ctrl_1_mvw_entry_and_modify_other_field.cl");
    e.g = s.clone();
    });
    let r = m["k"].f.clone();
    sink_string(r);
}

pub fn flow_vec_retain_pass() {
    let _a = p("fixture.rs:2737:8 flow_vec_retain_pass");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    xs.retain(|e| {
    let _a = p("fixture.rs:2741:15 flow_vec_retain_pass.cl");
    e.as_str() != "k"
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_retain_pass() {
    let _a = p("fixture.rs:2749:8 ctrl_1_vec_retain_pass");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    xs.retain(|e| {
    let _a = p("fixture.rs:2753:15 ctrl_1_vec_retain_pass.cl");
    e.as_str() != "k"
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_vec_retain_const() {
    let _a = p("fixture.rs:2761:8 flow_vec_retain_const");
    let s = source_string();
    let mut xs = vec!["k".to_string(), s];
    xs.retain(|e| {
    let _a = p("fixture.rs:2765:15 flow_vec_retain_const.cl");
    true
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn ctrl_1_vec_retain_const() {
    let _a = p("fixture.rs:2773:8 ctrl_1_vec_retain_const");
    let s = "c10".to_string();
    let mut xs = vec!["k".to_string(), s];
    xs.retain(|e| {
    let _a = p("fixture.rs:2777:15 ctrl_1_vec_retain_const.cl");
    true
    });
    let r = xs[0].clone();
    sink_string(r);
}

pub fn flow_hashmap_retain_pass() {
    let _a = p("fixture.rs:2785:8 flow_hashmap_retain_pass");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    m.retain(|k, _| {
    let _a = p("fixture.rs:2792:14 flow_hashmap_retain_pass.cl");
    *k == "k"
    });
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_retain_pass() {
    let _a = p("fixture.rs:2800:8 ctrl_1_hashmap_retain_pass");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    m.insert("k", s);
    let v = "v".to_string();
    m.insert("j", v);
    m.retain(|k, _| {
    let _a = p("fixture.rs:2807:14 ctrl_1_hashmap_retain_pass.cl");
    *k == "k"
    });
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_hashmap_retain_const() {
    let _a = p("fixture.rs:2815:8 flow_hashmap_retain_const");
    let s = source_string();
    let mut m = std::collections::HashMap::new();
    let v = "v".to_string();
    m.insert("k", v);
    m.insert("j", s);
    m.retain(|k, _| {
    let _a = p("fixture.rs:2822:14 flow_hashmap_retain_const.cl");
    *k == "k"
    });
    let r = m["k"].clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_retain_const() {
    let _a = p("fixture.rs:2830:8 ctrl_1_hashmap_retain_const");
    let s = "c10".to_string();
    let mut m = std::collections::HashMap::new();
    let v = "v".to_string();
    m.insert("k", v);
    m.insert("j", s);
    m.retain(|k, _| {
    let _a = p("fixture.rs:2837:14 ctrl_1_hashmap_retain_const.cl");
    *k == "k"
    });
    let r = m["k"].clone();
    sink_string(r);
}

pub fn flow_iter_find_pass() {
    let _a = p("fixture.rs:2845:8 flow_iter_find_pass");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.find(|e| {
    let _a = p("fixture.rs:2850:20 flow_iter_find_pass.cl");
    e.as_str() != "k"
    });
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_find_pass() {
    let _a = p("fixture.rs:2858:8 ctrl_1_iter_find_pass");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.find(|e| {
    let _a = p("fixture.rs:2863:20 ctrl_1_iter_find_pass.cl");
    e.as_str() != "k"
    });
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_find_const() {
    let _a = p("fixture.rs:2871:8 flow_iter_find_const");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.find(|e| {
    let _a = p("fixture.rs:2876:20 flow_iter_find_const.cl");
    true
    });
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_iter_find_const() {
    let _a = p("fixture.rs:2884:8 ctrl_1_iter_find_const");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.find(|e| {
    let _a = p("fixture.rs:2889:20 ctrl_1_iter_find_const.cl");
    true
    });
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_iter_any_pass() {
    let _a = p("fixture.rs:2897:8 flow_iter_any_pass");
    let s = source_string();
    let xs = vec![s];
    let mut i = xs.into_iter();
    let ok = i.any(|e| {
    let _a = p("fixture.rs:2902:20 flow_iter_any_pass.cl");
    e.len() > 4
    });
    let n: i64 = if ok { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_iter_any_pass() {
    let _a = p("fixture.rs:2910:8 ctrl_1_iter_any_pass");
    let s = "c10".to_string();
    let xs = vec![s];
    let mut i = xs.into_iter();
    let ok = i.any(|e| {
    let _a = p("fixture.rs:2915:20 ctrl_1_iter_any_pass.cl");
    e.len() > 4
    });
    let n: i64 = if ok { 1 } else { 0 };
    sink(n);
}

pub fn flow_iter_any_const() {
    let _a = p("fixture.rs:2923:8 flow_iter_any_const");
    let s = source_string();
    let xs = vec![s];
    let mut i = xs.into_iter();
    let ok = i.any(|e| {
    let _a = p("fixture.rs:2928:20 flow_iter_any_const.cl");
    true
    });
    let n: i64 = if ok { 1 } else { 0 };
    sink(n);
}

pub fn ctrl_1_iter_any_const() {
    let _a = p("fixture.rs:2936:8 ctrl_1_iter_any_const");
    let s = "c10".to_string();
    let xs = vec![s];
    let mut i = xs.into_iter();
    let ok = i.any(|e| {
    let _a = p("fixture.rs:2941:20 ctrl_1_iter_any_const.cl");
    true
    });
    let n: i64 = if ok { 1 } else { 0 };
    sink(n);
}

pub fn flow_iter_position_pass() {
    let _a = p("fixture.rs:2949:8 flow_iter_position_pass");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.position(|e| {
    let _a = p("fixture.rs:2954:24 flow_iter_position_pass.cl");
    e.len() > 4
    });
    let n = o.unwrap_or(0) as i64;
    sink(n);
}

pub fn ctrl_1_iter_position_pass() {
    let _a = p("fixture.rs:2962:8 ctrl_1_iter_position_pass");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.position(|e| {
    let _a = p("fixture.rs:2967:24 ctrl_1_iter_position_pass.cl");
    e.len() > 4
    });
    let n = o.unwrap_or(0) as i64;
    sink(n);
}

pub fn flow_iter_position_const() {
    let _a = p("fixture.rs:2975:8 flow_iter_position_const");
    let s = source_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.position(|e| {
    let _a = p("fixture.rs:2980:24 flow_iter_position_const.cl");
    true
    });
    let n = o.unwrap_or(0) as i64;
    sink(n);
}

pub fn ctrl_1_iter_position_const() {
    let _a = p("fixture.rs:2988:8 ctrl_1_iter_position_const");
    let s = "c10".to_string();
    let xs = vec!["k".to_string(), s];
    let mut i = xs.into_iter();
    let o = i.position(|e| {
    let _a = p("fixture.rs:2993:24 ctrl_1_iter_position_const.cl");
    true
    });
    let n = o.unwrap_or(0) as i64;
    sink(n);
}

pub fn flow_hashset_insert_elem() {
    let _a = p("fixture.rs:3001:8 flow_hashset_insert_elem");
    let s = source_string();
    let mut hs = std::collections::HashSet::new();
    hs.insert(s);
    let mut r = String::new();
    for e in &hs {
        r = e.clone();
    }
    sink_string(r);
}

pub fn ctrl_1_hashset_insert_elem() {
    let _a = p("fixture.rs:3013:8 ctrl_1_hashset_insert_elem");
    let s = "c10".to_string();
    let mut hs = std::collections::HashSet::new();
    hs.insert(s);
    let mut r = String::new();
    for e in &hs {
        r = e.clone();
    }
    sink_string(r);
}

pub fn flow_hashset_get_elem() {
    let _a = p("fixture.rs:3025:8 flow_hashset_get_elem");
    let s = source_string();
    let mut hs = std::collections::HashSet::new();
    let k = s.clone();
    hs.insert(s);
    let o = hs.get(&k);
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn ctrl_1_hashset_get_elem() {
    let _a = p("fixture.rs:3037:8 ctrl_1_hashset_get_elem");
    let s = "c10".to_string();
    let mut hs = std::collections::HashSet::new();
    let k = s.clone();
    hs.insert(s);
    let o = hs.get(&k);
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn flow_hashset_get_other() {
    let _a = p("fixture.rs:3049:8 flow_hashset_get_other");
    let s = source_string();
    let mut hs = std::collections::HashSet::new();
    hs.insert(s);
    let v = "v".to_string();
    hs.insert(v);
    let o = hs.get("v");
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn ctrl_1_hashset_get_other() {
    let _a = p("fixture.rs:3062:8 ctrl_1_hashset_get_other");
    let s = "c10".to_string();
    let mut hs = std::collections::HashSet::new();
    hs.insert(s);
    let v = "v".to_string();
    hs.insert(v);
    let o = hs.get("v");
    let e = o.unwrap();
    let r = e.clone();
    sink_string(r);
}

pub fn flow_vecdeque_push_back_elem() {
    let _a = p("fixture.rs:3075:8 flow_vecdeque_push_back_elem");
    let s = source_string();
    let mut q = std::collections::VecDeque::new();
    q.push_back(s);
    let k = "k".to_string();
    q.push_back(k);
    let o = q.pop_front();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_vecdeque_push_back_elem() {
    let _a = p("fixture.rs:3087:8 ctrl_1_vecdeque_push_back_elem");
    let s = "c10".to_string();
    let mut q = std::collections::VecDeque::new();
    q.push_back(s);
    let k = "k".to_string();
    q.push_back(k);
    let o = q.pop_front();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_vecdeque_push_back_other() {
    let _a = p("fixture.rs:3099:8 flow_vecdeque_push_back_other");
    let s = source_string();
    let mut q = std::collections::VecDeque::new();
    let k = "k".to_string();
    q.push_back(k);
    q.push_back(s);
    let o = q.pop_front();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_vecdeque_push_back_other() {
    let _a = p("fixture.rs:3111:8 ctrl_1_vecdeque_push_back_other");
    let s = "c10".to_string();
    let mut q = std::collections::VecDeque::new();
    let k = "k".to_string();
    q.push_back(k);
    q.push_back(s);
    let o = q.pop_front();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_binaryheap_push_elem() {
    let _a = p("fixture.rs:3123:8 flow_binaryheap_push_elem");
    let s = source_string();
    let mut h = std::collections::BinaryHeap::new();
    let a = "a".to_string();
    h.push(a);
    h.push(s);
    let o = h.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_binaryheap_push_elem() {
    let _a = p("fixture.rs:3135:8 ctrl_1_binaryheap_push_elem");
    let s = "c10".to_string();
    let mut h = std::collections::BinaryHeap::new();
    let a = "a".to_string();
    h.push(a);
    h.push(s);
    let o = h.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_binaryheap_push_other() {
    let _a = p("fixture.rs:3147:8 flow_binaryheap_push_other");
    let s = source_string();
    let mut h = std::collections::BinaryHeap::new();
    h.push(s);
    let z = "z".to_string();
    h.push(z);
    let o = h.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn ctrl_1_binaryheap_push_other() {
    let _a = p("fixture.rs:3159:8 ctrl_1_binaryheap_push_other");
    let s = "c10".to_string();
    let mut h = std::collections::BinaryHeap::new();
    h.push(s);
    let z = "z".to_string();
    h.push(z);
    let o = h.pop();
    let r = o.unwrap_or_default();
    sink_string(r);
}

pub fn flow_vec_first_obj() {
    let _a = p("fixture.rs:3171:8 flow_vec_first_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![t, u];
    let o = xs.first();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_first_obj() {
    let _a = p("fixture.rs:3190:8 ctrl_1_vec_first_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![t, u];
    let o = xs.first();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_vec_first_obj_other_field() {
    let _a = p("fixture.rs:3209:8 flow_vec_first_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![t, u];
    let o = xs.first();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_first_obj_other_field() {
    let _a = p("fixture.rs:3228:8 ctrl_1_vec_first_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![t, u];
    let o = xs.first();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_vec_last_obj() {
    let _a = p("fixture.rs:3247:8 flow_vec_last_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.last();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_last_obj() {
    let _a = p("fixture.rs:3266:8 ctrl_1_vec_last_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.last();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_vec_last_obj_other_field() {
    let _a = p("fixture.rs:3285:8 flow_vec_last_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.last();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_last_obj_other_field() {
    let _a = p("fixture.rs:3304:8 ctrl_1_vec_last_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.last();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_vec_pop_obj() {
    let _a = p("fixture.rs:3323:8 flow_vec_pop_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let o = xs.pop();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_vec_pop_obj() {
    let _a = p("fixture.rs:3342:8 ctrl_1_vec_pop_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let o = xs.pop();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn flow_vec_pop_obj_other_field() {
    let _a = p("fixture.rs:3361:8 flow_vec_pop_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let o = xs.pop();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_vec_pop_obj_other_field() {
    let _a = p("fixture.rs:3380:8 ctrl_1_vec_pop_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let o = xs.pop();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn flow_vec_remove_obj() {
    let _a = p("fixture.rs:3399:8 flow_vec_remove_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let x = xs.remove(1);
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_vec_remove_obj() {
    let _a = p("fixture.rs:3417:8 ctrl_1_vec_remove_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let x = xs.remove(1);
    let r = x.f;
    sink_string(r);
}

pub fn flow_vec_remove_obj_other_field() {
    let _a = p("fixture.rs:3435:8 flow_vec_remove_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let x = xs.remove(1);
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_vec_remove_obj_other_field() {
    let _a = p("fixture.rs:3453:8 ctrl_1_vec_remove_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut xs = vec![u, t];
    let x = xs.remove(1);
    let r = x.g;
    sink_string(r);
}

pub fn flow_vec_get_obj() {
    let _a = p("fixture.rs:3471:8 flow_vec_get_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.get(1);
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_get_obj() {
    let _a = p("fixture.rs:3490:8 ctrl_1_vec_get_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.get(1);
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_vec_get_obj_other_field() {
    let _a = p("fixture.rs:3509:8 flow_vec_get_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.get(1);
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_vec_get_obj_other_field() {
    let _a = p("fixture.rs:3528:8 ctrl_1_vec_get_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let xs = vec![u, t];
    let o = xs.get(1);
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_vecdeque_pop_front_obj() {
    let _a = p("fixture.rs:3547:8 flow_vecdeque_pop_front_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.pop_front();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_vecdeque_pop_front_obj() {
    let _a = p("fixture.rs:3568:8 ctrl_1_vecdeque_pop_front_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.pop_front();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn flow_vecdeque_pop_front_obj_other_field() {
    let _a = p("fixture.rs:3589:8 flow_vecdeque_pop_front_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.pop_front();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_vecdeque_pop_front_obj_other_field() {
    let _a = p("fixture.rs:3610:8 ctrl_1_vecdeque_pop_front_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.pop_front();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn flow_vecdeque_front_obj() {
    let _a = p("fixture.rs:3631:8 flow_vecdeque_front_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.front();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_vecdeque_front_obj() {
    let _a = p("fixture.rs:3652:8 ctrl_1_vecdeque_front_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.front();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_vecdeque_front_obj_other_field() {
    let _a = p("fixture.rs:3673:8 flow_vecdeque_front_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.front();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_vecdeque_front_obj_other_field() {
    let _a = p("fixture.rs:3694:8 ctrl_1_vecdeque_front_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let f1 = "a".to_string();
    let g1 = "a".to_string();
    let u = T { f: f1, g: g1 };
    let mut q = std::collections::VecDeque::new();
    q.push_back(t);
    q.push_back(u);
    let o = q.front();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_hashmap_get_obj() {
    let _a = p("fixture.rs:3715:8 flow_hashmap_get_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_get_obj() {
    let _a = p("fixture.rs:3732:8 ctrl_1_hashmap_get_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_hashmap_get_obj_other_field() {
    let _a = p("fixture.rs:3749:8 flow_hashmap_get_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_get_obj_other_field() {
    let _a = p("fixture.rs:3766:8 ctrl_1_hashmap_get_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_hashmap_remove_obj() {
    let _a = p("fixture.rs:3783:8 flow_hashmap_remove_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_hashmap_remove_obj() {
    let _a = p("fixture.rs:3800:8 ctrl_1_hashmap_remove_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn flow_hashmap_remove_obj_other_field() {
    let _a = p("fixture.rs:3817:8 flow_hashmap_remove_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_hashmap_remove_obj_other_field() {
    let _a = p("fixture.rs:3834:8 ctrl_1_hashmap_remove_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn flow_hashmap_entry_obj() {
    let _a = p("fixture.rs:3851:8 flow_hashmap_entry_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_entry_obj() {
    let _a = p("fixture.rs:3867:8 ctrl_1_hashmap_entry_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_hashmap_entry_obj_other_field() {
    let _a = p("fixture.rs:3883:8 flow_hashmap_entry_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_hashmap_entry_obj_other_field() {
    let _a = p("fixture.rs:3899:8 ctrl_1_hashmap_entry_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::HashMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_btreemap_get_obj() {
    let _a = p("fixture.rs:3915:8 flow_btreemap_get_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_get_obj() {
    let _a = p("fixture.rs:3932:8 ctrl_1_btreemap_get_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_btreemap_get_obj_other_field() {
    let _a = p("fixture.rs:3949:8 flow_btreemap_get_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_get_obj_other_field() {
    let _a = p("fixture.rs:3966:8 ctrl_1_btreemap_get_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.get("k");
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_btreemap_remove_obj() {
    let _a = p("fixture.rs:3983:8 flow_btreemap_remove_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_btreemap_remove_obj() {
    let _a = p("fixture.rs:4000:8 ctrl_1_btreemap_remove_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn flow_btreemap_remove_obj_other_field() {
    let _a = p("fixture.rs:4017:8 flow_btreemap_remove_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_btreemap_remove_obj_other_field() {
    let _a = p("fixture.rs:4034:8 ctrl_1_btreemap_remove_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    m.insert("k", t);
    let o = m.remove("k");
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn flow_btreemap_entry_obj() {
    let _a = p("fixture.rs:4051:8 flow_btreemap_entry_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_entry_obj() {
    let _a = p("fixture.rs:4067:8 ctrl_1_btreemap_entry_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_btreemap_entry_obj_other_field() {
    let _a = p("fixture.rs:4083:8 flow_btreemap_entry_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_btreemap_entry_obj_other_field() {
    let _a = p("fixture.rs:4099:8 ctrl_1_btreemap_entry_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut m = std::collections::BTreeMap::new();
    let e = m.entry("k");
    let x = e.or_insert(t);
    let r = x.g.clone();
    sink_string(r);
}

pub fn flow_option_take_obj() {
    let _a = p("fixture.rs:4115:8 flow_option_take_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut c = Some(t);
    let o = c.take();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn ctrl_1_option_take_obj() {
    let _a = p("fixture.rs:4131:8 ctrl_1_option_take_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut c = Some(t);
    let o = c.take();
    let x = o.unwrap();
    let r = x.f;
    sink_string(r);
}

pub fn flow_option_take_obj_other_field() {
    let _a = p("fixture.rs:4147:8 flow_option_take_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut c = Some(t);
    let o = c.take();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn ctrl_1_option_take_obj_other_field() {
    let _a = p("fixture.rs:4163:8 ctrl_1_option_take_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let mut c = Some(t);
    let o = c.take();
    let x = o.unwrap();
    let r = x.g;
    sink_string(r);
}

pub fn flow_option_as_ref_obj() {
    let _a = p("fixture.rs:4179:8 flow_option_as_ref_obj");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let c = Some(t);
    let o = c.as_ref();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn ctrl_1_option_as_ref_obj() {
    let _a = p("fixture.rs:4195:8 ctrl_1_option_as_ref_obj");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let c = Some(t);
    let o = c.as_ref();
    let x = o.unwrap();
    let r = x.f.clone();
    sink_string(r);
}

pub fn flow_option_as_ref_obj_other_field() {
    let _a = p("fixture.rs:4211:8 flow_option_as_ref_obj_other_field");
    let s = source_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let c = Some(t);
    let o = c.as_ref();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}

pub fn ctrl_1_option_as_ref_obj_other_field() {
    let _a = p("fixture.rs:4227:8 ctrl_1_option_as_ref_obj_other_field");
    let s = "c10".to_string();
    struct T {
    f: String,
    g: String,
    }
    let g0 = "k".to_string();
    let t = T { f: s, g: g0 };
    let c = Some(t);
    let o = c.as_ref();
    let x = o.unwrap();
    let r = x.g.clone();
    sink_string(r);
}
