// account: the trading accounts, their limits and the value they have open on the books.
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

/// Limits bound what one account may have on the books.
pub struct Limits {
    pub max_qty: i64,
    pub max_open: i64,
}

pub const RETAIL: Limits = Limits { max_qty: 500, max_open: 200000 };
pub const PROFESSIONAL: Limits = Limits { max_qty: 100000, max_open: 100000000 };

/// Account is one trading account.
pub struct Account {
    pub id: String,
    pub owner: String,
    pub limits: Limits,
    pub open: i64,
}

pub type AccountRef = Rc<RefCell<Account>>;

/// Refusal is the error of a rule.
pub struct Refusal {
    account: String,
    reason: &'static str,
    value: i64,
}

impl Refusal {
    fn new(a: &Account, reason: &'static str, value: i64) -> Refusal {
        {{probe}}
        Refusal { account: a.id.clone(), reason, value }
    }

    pub fn message(&self) -> String {
        {{probe}}
        format!("{}: {} {}", self.account, self.reason, self.value)
    }
}

/// Rule is a check that an order passes before it may rest on a book.
pub trait Rule {
    fn check(&self, a: &Account, qty: i64, price: i64) -> Result<(), Refusal>;
}

struct Positive;

impl Rule for Positive {
    fn check(&self, a: &Account, qty: i64, price: i64) -> Result<(), Refusal> {
        {{probe}}
        if qty <= 0 {
            return Err(Refusal::new(a, "bad quantity", qty));
        }
        if price <= 0 {
            return Err(Refusal::new(a, "bad price", price));
        }
        Ok(())
    }
}

struct Size;

impl Rule for Size {
    fn check(&self, a: &Account, qty: i64, _price: i64) -> Result<(), Refusal> {
        {{probe}}
        if qty > a.limits.max_qty {
            return Err(Refusal::new(a, "size over limit", qty));
        }
        Ok(())
    }
}

struct Exposure;

impl Rule for Exposure {
    fn check(&self, a: &Account, qty: i64, price: i64) -> Result<(), Refusal> {
        {{probe}}
        let next = a.open + qty * price;
        if next > a.limits.max_open {
            return Err(Refusal::new(a, "open value over limit", next));
        }
        Ok(())
    }
}

/// Registry holds the accounts by their ids and the rules they are held to.
pub struct Registry {
    accounts: BTreeMap<String, AccountRef>,
    rules: Vec<Box<dyn Rule>>,
}

impl Registry {
    pub fn new() -> Registry {
        {{probe}}
        Registry { accounts: BTreeMap::new(), rules: vec![Box::new(Positive), Box::new(Size), Box::new(Exposure)] }
    }

    /// add opens an account. An id that is taken keeps its account.
    pub fn add(&mut self, a: Account) -> bool {
        {{probe}}
        if self.accounts.contains_key(&a.id) {
            return false;
        }
        {{layer "regs"}}self.accounts.insert(a.id.clone(), Rc::new(RefCell::new(a)));
        true
    }

    pub fn find(&self, id: &str) -> Option<AccountRef> {
        {{probe}}
        self.accounts.get(id).cloned()
    }

    /// check runs every rule in turn and returns the first refusal.
    pub fn check(&self, a: &Account, qty: i64, price: i64) -> Result<(), Refusal> {
        {{probe}}
        for rule in &self.rules {
            rule.{{layer "rule"}}check(a, qty, price)?;
        }
        Ok(())
    }
}
