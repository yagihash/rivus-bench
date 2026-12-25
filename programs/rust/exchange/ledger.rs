// ledger: the double-entry journal of the trades: what one account gives, another one gets.
use crate::book::Order;
use std::collections::BTreeMap;

/// CASH is the asset that trades are paid in; every other asset is a symbol.
pub const CASH: &str = "cash";

/// HOUSE is the account of the fees.
const HOUSE: &str = "house-fee";

/// Entry is one line of the journal.
pub struct Entry {
    pub seq: i64,
    pub account: String,
    pub asset: String,
    pub amount: i64,
    pub memo: String,
}

/// Ledger keeps the balance of each account in each asset.
pub struct Ledger {
    balances: BTreeMap<String, BTreeMap<String, i64>>,
    seq: i64,
}

impl Ledger {
    pub fn new() -> Ledger {
        
        Ledger { balances: BTreeMap::new(), seq: 0 }
    }

    fn post(&mut self, account: &str, asset: &str, amount: i64, memo: &str) -> Entry {
        
        let held = self.balances.entry(account.to_string()).or_default();
        *held.entry(asset.to_string()).or_insert(0) += amount;
        self.seq += 1;
        Entry { seq: self.seq, account: account.to_string(), asset: asset.to_string(), amount, memo: memo.to_string() }
    }

    /// record books a trade between two orders: the asset against the cash, and a fee from each side.
    pub fn record(&mut self, buy: &Order, sell: &Order, price: i64, qty: i64) -> Vec<Entry> {
        
        let cash = price * qty;
        let fee = cash / 1000 + 1;
        vec![
            self.post(&buy.account, CASH, -cash, &buy.note),
            self.post(&sell.account, CASH, cash, &sell.note),
            self.post(&buy.account, &buy.symbol, qty, &buy.note),
            self.post(&sell.account, &sell.symbol, -qty, &sell.note),
            self.post(&buy.account, CASH, -fee, &format!("fee {}", buy.reference)),
            self.post(&sell.account, CASH, -fee, &format!("fee {}", sell.reference)),
            self.post(HOUSE, CASH, 2 * fee, "fees"),
        ]
    }

    /// balance returns what the account holds of the asset.
    pub fn balance(&self, account: &str, asset: &str) -> i64 {
        
        match self.balances.get(account) {
            Some(held) => held.get(asset).copied().unwrap_or(0),
            None => 0,
        }
    }

    /// accounts returns the accounts that have traded, the fee account among them, in the order of their names.
    pub fn accounts(&self) -> impl Iterator<Item = &String> {
        
        self.balances.keys()
    }
}
