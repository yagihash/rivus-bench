// push: the receiver that sends a message on the fake network. `prefix` is the stage that makes the name of the message.
use crate::fakes_conn::{Conn, Frame};
use crate::pipe_stage::{zip, Stage};
use crate::pipe_types::{Rec, Receiver};

pub struct Push<'a> {
    pub conn: &'a mut Conn,
    pub prefix: &'a mut Stage<String>,
}

impl Receiver for Push<'_> {
    /// take sends the message of the record: its name and its id.
    fn take(&mut self, r: &Rec) {
        {{probe}}
        let name = self.prefix.{{layer "pfx"}}run(r.name.clone());
        let pr = {{layer "zip"}}zip(r.id, name);
        self.conn.write(Frame { kind: 3, n: pr.key, text: format!("{}#{}", pr.val, pr.key) });
    }
}
