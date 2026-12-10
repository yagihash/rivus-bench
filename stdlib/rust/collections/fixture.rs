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
    let n = 1;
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
    let n = 1;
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
