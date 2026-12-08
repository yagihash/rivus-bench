// respond: the status, the body and, if there is one, the pushed message go to the connection.
use crate::fakes_conn::{Conn, Frame};
use crate::svc_service::Reply;

pub fn respond(out: &mut Conn, res: &Reply) {
    {{probe}}
    out.write(Frame { kind: 3, n: res.status, text: String::new() });
    {{sink "k-status"}}sink_at("k-status", res.status);
    out.write(Frame { kind: 4, n: 0, text: res.body.clone() });
    {{sink "k-body"}}sink_string_at("k-body", &res.body);
    if !res.push.is_empty() {
        out.write(Frame { kind: 5, n: 0, text: res.push.clone() });
        {{sink "k-push"}}sink_string_at("k-push", &res.push);
    }
}
