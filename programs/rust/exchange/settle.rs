// settle: nets the day into one amount for each account, its cash and its positions at the average price.
use crate::ledger::{Ledger, CASH};
use crate::tape::Tape;

/// Statement is what one account is worth at the end of the day.
pub struct Statement {
    pub account: String,
    pub value: i64,
}

impl Statement {
    /// line is the statement as the settlement file holds it.
    pub fn line(&self, day: &str) -> String {
        
        format!("{} {} {}", day, self.account, self.value)
    }
}

/// net returns the statements in the order of the accounts.
pub fn net(l: &Ledger, t: &Tape) -> Vec<Statement> {
    
    let mut statements = Vec::new();
    for account in l.accounts() {
        let mut value = l.balance(account, CASH);
        for symbol in t.symbols() {
            let held = l.balance(account, symbol);
            value += held * t.average(symbol);
        }
        statements.push(Statement { account: account.clone(), value });
    }
    statements
}
