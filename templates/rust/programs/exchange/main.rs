// An order-matching gateway: members send requests as binary frames, and the gateway checks them against the accounts, keeps the
// order books and answers.
use crate::book::Side;
use crate::effects::{receive, Effects};
use crate::feed::{send, serve, typed};
use crate::gateway::Gateway;
use crate::message::{Cancel, CancelAll, Close, Depth, Exposure, Modify, NewOrder, Open, Tier};

/// book_build opens an account, puts two bids and an offer on a book and asks for the depth of it.
pub fn book_build() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "tb"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "sb"}}serve(&mut g, {{layer "nb"}}send(16, &[
        &Open { account: input.account.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account.clone(), reference: input.reference2.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty2, price: input.price2, note: "day".to_string() },
        &NewOrder { account: input.account.clone(), reference: "offer".to_string(), symbol: input.symbol.clone(), side: Side::Sell, qty: 3, price: 5000, note: input.note2.clone() },
        &Depth { symbol: input.symbol.clone(), levels: 5 },
    ]));
    {{layer "rb"}}receive(&out);
}

/// book_amend changes a resting order, cancels another one and reports what the account has open.
pub fn book_amend() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "ta"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "sa"}}serve(&mut g, {{layer "na"}}send(7, &[
        &Open { account: input.account.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Sell, qty: 40, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account.clone(), reference: input.reference2.clone(), symbol: input.symbol.clone(), side: Side::Sell, qty: input.qty2, price: 75, note: input.note2.clone() },
        &Modify { account: input.account.clone(), reference: input.reference.clone(), qty: input.qty, price: input.price },
        &Cancel { account: input.account.clone(), reference: input.reference2.clone() },
        &Exposure { account: input.account.clone() },
    ]));
    {{layer "ra"}}receive(&out);
}

/// book_refuse sends orders that the gateway must refuse: one over the size of a retail account, one for an account that is not
/// open, one with a reference that is in use and a cancel of an order that is not there.
pub fn book_refuse() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "tr"}}typed();
    let mut g = Gateway::new(&mut out);
    let house = "house".to_string();
    {{layer "sr"}}serve(&mut g, {{layer "nr"}}send(64, &[
        &Open { account: house.clone(), owner: input.owner.clone(), tier: Tier::Retail },
        &NewOrder { account: house.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: 900, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account2.clone(), reference: "stray".to_string(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty, price: 10, note: input.note.clone() },
        &NewOrder { account: house.clone(), reference: "first".to_string(), symbol: input.symbol.clone(), side: Side::Buy, qty: 20, price: 30, note: "day".to_string() },
        &NewOrder { account: house.clone(), reference: "first".to_string(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty2, price: input.price2, note: input.note2.clone() },
        &Cancel { account: house.clone(), reference: input.reference2.clone() },
        &Exposure { account: house.clone() },
    ]));
    {{layer "rr"}}receive(&out);
}

/// book_sweep has two accounts on one book, takes every order of the first one off and asks for what is left.
pub fn book_sweep() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "ts"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "ss"}}serve(&mut g, {{layer "ns"}}send(33, &[
        &Open { account: input.account.clone(), owner: "desk one".to_string(), tier: Tier::Professional },
        &Open { account: input.account2.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account2.clone(), reference: input.reference2.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty2, price: input.price2, note: input.note2.clone() },
        &CancelAll { account: input.account.clone() },
        &Depth { symbol: input.symbol.clone(), levels: 3 },
        &Exposure { account: input.account2.clone() },
    ]));
    {{layer "rs"}}receive(&out);
}

/// book_cross has a buyer take what two offers of another account hold, as far as the size of the order goes.
pub fn book_cross() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "tc"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "sc"}}serve(&mut g, {{layer "nc"}}send(48, &[
        &Open { account: input.account.clone(), owner: "desk one".to_string(), tier: Tier::Professional },
        &Open { account: input.account2.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Sell, qty: input.qty, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account.clone(), reference: "second".to_string(), symbol: input.symbol.clone(), side: Side::Sell, qty: 8, price: input.price2, note: "day".to_string() },
        &NewOrder { account: input.account2.clone(), reference: input.reference2.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: 10, price: 2000, note: input.note2.clone() },
        &Depth { symbol: input.symbol.clone(), levels: 5 },
    ]));
    {{layer "rc"}}receive(&out);
}

/// book_take sends one typed order against a book that already offers at two prices.
pub fn book_take() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "tk"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "sk"}}serve(&mut g, {{layer "nk"}}send(21, &[
        &Open { account: "maker".to_string(), owner: "desk one".to_string(), tier: Tier::Professional },
        &Open { account: input.account.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: "maker".to_string(), reference: "low".to_string(), symbol: "ACME".to_string(), side: Side::Sell, qty: 40, price: 25, note: "resting".to_string() },
        &NewOrder { account: "maker".to_string(), reference: "high".to_string(), symbol: "ACME".to_string(), side: Side::Sell, qty: 40, price: 55, note: "resting".to_string() },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: "ACME".to_string(), side: Side::Buy, qty: input.qty, price: input.price, note: input.note.clone() },
        &Depth { symbol: "ACME".to_string(), levels: 2 },
        &Exposure { account: input.account.clone() },
    ]));
    {{layer "rk"}}receive(&out);
}

/// book_close has two accounts trade and then settles the day.
pub fn book_close() {
    {{probe}}
    let mut out = Effects::new();
    let input = {{layer "td"}}typed();
    let mut g = Gateway::new(&mut out);
    {{layer "sd"}}serve(&mut g, {{layer "nd"}}send(56, &[
        &Open { account: input.account.clone(), owner: "desk one".to_string(), tier: Tier::Professional },
        &Open { account: input.account2.clone(), owner: input.owner.clone(), tier: Tier::Professional },
        &NewOrder { account: input.account.clone(), reference: input.reference.clone(), symbol: input.symbol.clone(), side: Side::Sell, qty: input.qty, price: input.price, note: input.note.clone() },
        &NewOrder { account: input.account2.clone(), reference: input.reference2.clone(), symbol: input.symbol.clone(), side: Side::Buy, qty: input.qty2, price: input.price2, note: input.note2.clone() },
        &Close { day: input.day.clone() },
    ]));
    {{layer "rd"}}receive(&out);
}
