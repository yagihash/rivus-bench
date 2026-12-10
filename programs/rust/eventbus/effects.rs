// effects: the fake writes of the program. The dead letters wait in a Vec, and the file of them has one writer, a scoped thread that
// runs once the loop is over.
use crate::bus::Event;
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::subs::Out;

/// Effects is where the program writes to.
pub struct Effects {
    db: Db,
    net: Conn,
    fs: Fs,
    pending: Vec<String>,
}

impl Effects {
    pub fn new() -> Effects {
        
        Effects { db: Db::new(), net: Conn::new(), fs: Fs::new(), pending: Vec::new() }
    }

    /// publish sends a metric line.
    pub fn publish(&mut self, line: &str) {
        
        self.net.write(Frame { kind: 1, n: 0, text: line.to_string() });
        sink_string_at("k-metric", line);
    }

    /// dead_letter keeps an event that nobody took for the writer of the dead-letter file, and counts it in the metrics.
    pub fn dead_letter(&mut self, ev: &Event) {
        
        self.pending.push(format!("{}|{}", ev.topic, ev.text));
        self.publish(&format!("dead:{}", ev.topic));
    }

    /// last writes the last text that was seen, to the summary.
    pub fn last(&mut self, s: &str) {
        
        self.fs.write_file("last", s);
        sink_string_at("k-last", s);
    }

    /// finish writes the dead letters to their file on the one writer thread, and reports what the file holds once it has joined.
    pub fn finish(&mut self) {
        
        let pending = &self.pending;
        let fs = &mut self.fs;
        let written = std::thread::scope(|s| {
            
            let h = s.spawn(|| {
                
                for line in pending.iter() {
                    fs.append("dead", line);
                }
                fs.read_all("dead")
            });
            h.join().unwrap()
        });
        sink_string_at("k-dead", &written);
    }
}

impl Out for Effects {
    /// audit writes the audit row of an event.
    fn audit(&mut self, ev: &Event) {
        
        self.db.insert(Row { key: ev.topic.len() as i64, name: ev.topic.clone(), qty: ev.n, note: ev.text.clone() });
        sink_string_at("k-audit", &format!("{}|{}", ev.n, ev.text));
    }

    /// reject sends the event of a topic that was over the cap to the dead letters.
    fn reject(&mut self, topic: &str) {
        
        let over = Event { topic: String::from("over"), n: 0, text: topic.to_string() };
        self.dead_letter(&over);
    }
}
