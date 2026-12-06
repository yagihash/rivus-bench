use std::cell::RefCell;
use std::collections::BTreeMap;

struct State {
    lane: u8, // 0: nothing selected, 1: int, 2: string
    id: i64,
    val: i64,
    ints: BTreeMap<i64, i64>,
    strs: BTreeMap<i64, String>,
}

thread_local! {
    static ST: RefCell<State> = const { RefCell::new(State { lane: 0, id: -1, val: 0, ints: BTreeMap::new(), strs: BTreeMap::new() }) };
}

pub fn source(k: i64) -> i64 {
    ST.with(|s| {
        let s = s.borrow();
        if s.lane == 1 && s.id == k { s.val } else { 7 * k + 3 }
    })
}

pub fn source_string(k: i64) -> String {
    ST.with(|s| {
        let s = s.borrow();
        if s.lane == 2 && s.id == k { format!("src{}", s.val) } else { format!("const{}", k) }
    })
}

pub fn sink(j: i64, v: i64) {
    ST.with(|s| {
        s.borrow_mut().ints.insert(j, v);
    });
}

pub fn sink_string(j: i64, v: &str) {
    ST.with(|s| {
        s.borrow_mut().strs.insert(j, v.to_string());
    });
}

fn pass(lane: u8, k: i64, v: i64) -> String {
    ST.with(|s| {
        let mut s = s.borrow_mut();
        s.lane = lane;
        s.id = k;
        s.val = v;
        s.ints.clear();
        s.strs.clear();
    });
    if lane == 1 { crate::run::run_int() } else { crate::run::run_string() }
    ST.with(|s| {
        let s = s.borrow();
        let mut parts: Vec<String> = Vec::new();
        if lane == 1 {
            for (j, x) in &s.ints {
                parts.push(format!("\"{}\":{}", j, x));
            }
        } else {
            for (j, x) in &s.strs {
                parts.push(format!("\"{}\":\"{}\"", j, x));
            }
        }
        format!("{{{}}}", parts.join(","))
    })
}

fn run_all(flows: Option<String>) {
    let Some(list) = flows else {
        crate::run::run_int();
        crate::run::run_string();
        return;
    };
    let vals: Vec<i64> = list.split(',').map(|v| v.parse().unwrap()).collect();
    let mut lanes: Vec<String> = Vec::new();
    for (lane, name, count) in [(1u8, "int", crate::run::SOURCES_INT), (2u8, "string", crate::run::SOURCES_STRING)] {
        let mut ks: Vec<String> = Vec::new();
        for k in 0..count {
            let vs: Vec<String> = vals.iter().map(|v| format!("\"{}\":{}", v, pass(lane, k, *v))).collect();
            ks.push(format!("\"{}\":{{{}}}", k, vs.join(",")));
        }
        lanes.push(format!("\"{}\":{{{}}}", name, ks.join(",")));
    }
    println!("{{{}}}", lanes.join(","));
}

pub fn entry() {
    let args: Vec<String> = std::env::args().collect();
    let flows = if args.len() >= 3 && args[1] == "-flows" { Some(args[2].clone()) } else { None };
    let t = std::thread::Builder::new().stack_size(256 << 20).spawn(move || run_all(flows)).unwrap();
    t.join().unwrap();
}
