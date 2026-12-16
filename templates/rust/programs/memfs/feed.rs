// feed: the requests of the scenarios and the feed that reads them back from a fake connection. The fields of a request are the sources.
use crate::fakes_conn::{Conn, Frame};
use crate::model::Req;

/// request is what a client sends: its fields are the sources.
pub fn request() -> Req {
    {{probe}}
    Req {
        name: {{source "s-name"}}source_string_at("s-name"),
        other: {{source "s-fname2"}}source_string_at("s-fname2"),
        body: {{source "s-body"}}source_string_at("s-body"),
        owner: {{source "s-owner"}}source_string_at("s-owner"),
        group: {{source "s-group"}}source_string_at("s-group"),
        mode: {{source "s-mode"}}source_string_at("s-mode"),
        target: {{source "s-target"}}source_string_at("s-target"),
        hint: {{source "s-hint"}}source_string_at("s-hint"),
        xkey: {{source "s-xkey"}}source_string_at("s-xkey"),
        xval: {{source "s-xval"}}source_string_at("s-xval"),
        user: {{source "s-user"}}source_string_at("s-user"),
        cwd: {{source "s-cwd"}}source_string_at("s-cwd"),
        attr: "owner".to_string(),
        attr2: "colour".to_string(),
        newname: {{source "s-newname"}}source_string_at("s-newname"),
        flags: {{source "s-flags"}}source_at("s-flags"),
        off: {{source "s-off"}}source_at("s-off"),
        mpoint: {{source "s-mpoint"}}source_string_at("s-mpoint"),
        label: {{source "s-label"}}source_string_at("s-label"),
        quota: {{source "s-quota"}}source_string_at("s-quota"),
        slabel: {{source "s-slabel"}}source_string_at("s-slabel"),
    }
}

fn frame(kind: i64, text: &str) -> Frame {
    {{probe}}
    Frame { kind, n: 0, text: text.to_string() }
}

fn num(kind: i64, n: i64) -> Frame {
    {{probe}}
    Frame { kind, n, text: String::new() }
}

/// wire sends requests over a fake connection as frames: 1 name, 2 second name, 3 body, 4 owner, 5 group, 6 mode, 7 target, 8 hint, 9 key, 10 value, 11 user, 12 cwd, 13 and 14 the attribute names, 15 the new name, 16 flags, 17 offset, 18 mount
/// point, 19 label, 20 quota, 21 manifest label, and 0 to end a request.
pub fn wire(rs: &[Req]) -> Conn {
    {{probe}}
    let mut c = Conn::new();
    for r in rs {
        c.push(frame(1, &r.name));
        c.push(frame(2, &r.other));
        c.push(frame(3, &r.body));
        c.push(frame(4, &r.owner));
        c.push(frame(5, &r.group));
        c.push(frame(6, &r.mode));
        c.push(frame(7, &r.target));
        c.push(frame(8, &r.hint));
        c.push(frame(9, &r.xkey));
        c.push(frame(10, &r.xval));
        c.push(frame(11, &r.user));
        c.push(frame(12, &r.cwd));
        c.push(frame(13, &r.attr));
        c.push(frame(14, &r.attr2));
        c.push(frame(15, &r.newname));
        c.push(num(16, r.flags));
        c.push(num(17, r.off));
        c.push(frame(18, &r.mpoint));
        c.push(frame(19, &r.label));
        c.push(frame(20, &r.quota));
        c.push(frame(21, &r.slabel));
        c.push(frame(0, ""));
    }
    c
}

/// feed reads the requests back from the connection, in the order they were sent.
pub fn feed(mut c: Conn) -> Vec<Req> {
    {{probe}}
    let mut rs = Vec::new();
    let mut r = Req::default();
    while let Some(f) = c.read() {
        match f.kind {
            1 => {{layer "fnm"}}r.name = f.text,
            2 => {{layer "fot"}}r.other = f.text,
            3 => {{layer "fbd"}}r.body = f.text,
            4 => {{layer "fow"}}r.owner = f.text,
            5 => {{layer "fgr"}}r.group = f.text,
            6 => {{layer "fmo"}}r.mode = f.text,
            7 => {{layer "ftg"}}r.target = f.text,
            8 => {{layer "fhi"}}r.hint = f.text,
            9 => {{layer "fxk"}}r.xkey = f.text,
            10 => {{layer "fxv"}}r.xval = f.text,
            11 => {{layer "fus"}}r.user = f.text,
            12 => {{layer "fcw"}}r.cwd = f.text,
            13 => r.attr = f.text,
            14 => r.attr2 = f.text,
            15 => {{layer "fnn"}}r.newname = f.text,
            16 => {{layer "ffl"}}r.flags = f.n,
            17 => {{layer "fof"}}r.off = f.n,
            18 => {{layer "fmp"}}r.mpoint = f.text,
            19 => {{layer "flb"}}r.label = f.text,
            20 => {{layer "fqu"}}r.quota = f.text,
            21 => {{layer "fsl"}}r.slabel = f.text,
            _ => {
                rs.push(r);
                r = Req::default();
            }
        }
    }
    rs
}
