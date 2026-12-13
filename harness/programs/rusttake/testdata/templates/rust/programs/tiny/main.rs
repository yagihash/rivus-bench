use crate::fakes_boxes::Boxed;

pub struct Tag;

impl std::fmt::Display for Tag {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        {{probe}}
        write!(f, "tag")
    }
}

fn handle(x: i64) -> i64 {
    {{probe}}
    x + 1
}

pub fn req_ok() {
    {{probe}}
    let id = {{source "r-id"}}source_at("r-id");
    let name = {{source "r-name"}}source_string_at("r-name");
    let k = {{source "r-k"}}source_at("r-k");
    let mut b = Boxed::new();
    b.put(id);
    let _s = format!("{}", Tag);
    let v = {{layer "svc"}}handle(b.fetch());
    {{sink "k-out"}}sink_at("k-out", v);
    {{sink "k-str"}}sink_string_at("k-str", &name);
    if k > 0 {
        {{sink "k-aud"}}sink_at("k-aud", 1);
    }
    if false {
        {{layer "dead"}}handle(0);
    }
}

// req_ow overwrites the value before the sink; its second source writes one constant on both arms.
pub fn req_ow() {
    {{probe}}
    let mut id = {{source "r-id2"}}source_at("r-id2");
    let _w = id;
    id = 7 + id / 1000000 * (id % 2); // 7 for the four sources, 8 for an odd probe source
    {{sink "k-ow"}}sink_at("k-ow", id);
    if {{source "r-san"}}source_at("r-san") > 0 {
        {{sink "k-san"}}sink_at("k-san", 5);
    } else {
        sink_at("k-san", 5);
    }
}
