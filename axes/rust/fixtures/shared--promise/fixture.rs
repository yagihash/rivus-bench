use crate::rt::{p, sink, sink_string, source, source_string};

// shared--promise: for each type a flow function and its control, which differs from it in one line.

#[allow(non_upper_case_globals)]
static tx_a_int: std::sync::Mutex<Option<std::sync::mpsc::SyncSender<i64>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static rx_a_int: std::sync::Mutex<Option<std::sync::mpsc::Receiver<i64>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static tx_b_int: std::sync::Mutex<Option<std::sync::mpsc::SyncSender<i64>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static rx_b_int: std::sync::Mutex<Option<std::sync::mpsc::Receiver<i64>>> = std::sync::Mutex::new(None);

fn open_int() {
    let _a = p("fixture.rs:14:4 open_int");
    let (ta, ra) = std::sync::mpsc::sync_channel(1);
    let (tb, rb) = std::sync::mpsc::sync_channel(1);
    *tx_a_int.lock().unwrap() = Some(ta);
    *rx_a_int.lock().unwrap() = Some(ra);
    *tx_b_int.lock().unwrap() = Some(tb);
    *rx_b_int.lock().unwrap() = Some(rb);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:24:15 flow_int");
    open_int();
    tx_a_int.lock().unwrap().as_ref().unwrap().send(source()).unwrap();
    tx_b_int.lock().unwrap().as_ref().unwrap().send(20).unwrap();
    sink(rx_a_int.lock().unwrap().as_ref().unwrap().recv().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    open_int();
    tx_a_int.lock().unwrap().as_ref().unwrap().send(source()).unwrap();
    tx_b_int.lock().unwrap().as_ref().unwrap().send(20).unwrap();
    sink(rx_b_int.lock().unwrap().as_ref().unwrap().recv().unwrap());
}

#[allow(non_upper_case_globals)]
static tx_a_string: std::sync::Mutex<Option<std::sync::mpsc::SyncSender<String>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static rx_a_string: std::sync::Mutex<Option<std::sync::mpsc::Receiver<String>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static tx_b_string: std::sync::Mutex<Option<std::sync::mpsc::SyncSender<String>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static rx_b_string: std::sync::Mutex<Option<std::sync::mpsc::Receiver<String>>> = std::sync::Mutex::new(None);

fn open_string() {
    let _a = p("fixture.rs:49:4 open_string");
    let (ta, ra) = std::sync::mpsc::sync_channel(1);
    let (tb, rb) = std::sync::mpsc::sync_channel(1);
    *tx_a_string.lock().unwrap() = Some(ta);
    *rx_a_string.lock().unwrap() = Some(ra);
    *tx_b_string.lock().unwrap() = Some(tb);
    *rx_b_string.lock().unwrap() = Some(rb);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    open_string();
    tx_a_string.lock().unwrap().as_ref().unwrap().send(source_string()).unwrap();
    tx_b_string.lock().unwrap().as_ref().unwrap().send("c20".to_string()).unwrap();
    sink_string(rx_a_string.lock().unwrap().as_ref().unwrap().recv().unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    open_string();
    tx_a_string.lock().unwrap().as_ref().unwrap().send(source_string()).unwrap();
    tx_b_string.lock().unwrap().as_ref().unwrap().send("c20".to_string()).unwrap();
    sink_string(rx_b_string.lock().unwrap().as_ref().unwrap().recv().unwrap());
}
