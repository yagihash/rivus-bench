// session: the state the handlers share, held in a struct. Session derefs to its Stats, and flushes when it is dropped.
use crate::effects::Effects;
use crate::fakes_fs::Fs;
use std::ops::{Deref, DerefMut};

/// Stats is what the handlers count and remember.
#[derive(Default)]
pub struct Stats {
    pub id: i64,
    pub prefix: String,
    pub total: i64,
    pub clicks: i64,
    pub ticks: i64,
    pub seen: i64,
    pub alarm: bool,
    pub last: String,
    pub others: Vec<String>,
}

/// Session is the state and the effects of one run of the loop.
pub struct Session {
    stats: Stats,
    pub fx: Effects,
}

impl Session {
    /// new makes a session with an id and the prefix that the config file gives.
    pub fn new(id: i64, fs: Fs) -> Session {
        {{probe}}
        let fx = Effects::new(fs);
        let stats = Stats { id, prefix: fx.conf(), ..Stats::default() };
        Session { stats, fx }
    }
}

impl Deref for Session {
    type Target = Stats;

    fn deref(&self) -> &Stats {
        {{probe}}
        &self.stats
    }
}

impl DerefMut for Session {
    fn deref_mut(&mut self) -> &mut Stats {
        {{probe}}
        &mut self.stats
    }
}

impl Drop for Session {
    fn drop(&mut self) {
        {{probe}}
        let line = format!("{} {}", self.total, self.last);
        self.fx.flush(&line);
    }
}
