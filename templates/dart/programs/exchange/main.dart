// An order-matching gateway: the members' bytes come in chunks, the gateway checks each request and keeps the books, and the
// replies go back as frames.
import 'book.dart';
import 'effects.dart';
import 'feed.dart';
import 'gateway.dart';
import 'message.dart';

/// bookBuild opens an account, puts two bids and an offer on a book and asks for the depth of it.
void bookBuild() {
  {{probe}}
  final out = Effects();
  final req = {{layer "tb"}}typed();
  final g = Gateway(out);
  {{layer "sb"}}serve(g, {{layer "nb"}}send(16, [
    Open(account: req.account, owner: req.owner, tier: 0x50),
    NewOrder(account: req.account, ref: req.ref, symbol: req.symbol, side: buy, qty: req.qty, price: req.price, note: req.note),
    NewOrder(account: req.account, ref: req.ref2, symbol: req.symbol, side: buy, qty: req.qty2, price: req.price2, note: 'day'),
    NewOrder(account: req.account, ref: 'offer', symbol: req.symbol, side: sell, qty: 3, price: 5000, note: req.note2),
    Depth(symbol: req.symbol, levels: 5),
  ]));
  {{layer "rb"}}receive(out);
}

/// bookAmend changes a resting order, cancels another one and reports what the account has open.
void bookAmend() {
  {{probe}}
  final out = Effects();
  final req = {{layer "ta"}}typed();
  final g = Gateway(out);
  {{layer "sa"}}serve(g, {{layer "na"}}send(7, [
    Open(account: req.account, owner: req.owner, tier: 0x50),
    NewOrder(account: req.account, ref: req.ref, symbol: req.symbol, side: sell, qty: 40, price: req.price, note: req.note),
    NewOrder(account: req.account, ref: req.ref2, symbol: req.symbol, side: sell, qty: req.qty2, price: 75, note: req.note2),
    Modify(account: req.account, ref: req.ref, qty: req.qty, price: req.price),
    Cancel(account: req.account, ref: req.ref2),
    Exposure(account: req.account),
  ]));
  {{layer "ra"}}receive(out);
}

/// bookRefuse sends orders that the gateway must refuse: one over the size of a retail account, one for an account
/// that is not open, one with a reference that is in use and a cancel of an order that is not there.
void bookRefuse() {
  {{probe}}
  final out = Effects();
  final req = {{layer "tr"}}typed();
  final g = Gateway(out);
  {{layer "sr"}}serve(g, {{layer "nr"}}send(64, [
    Open(account: 'house', owner: req.owner, tier: 0x52),
    NewOrder(account: 'house', ref: req.ref, symbol: req.symbol, side: buy, qty: 900, price: req.price, note: req.note),
    NewOrder(account: req.account2, ref: 'stray', symbol: req.symbol, side: buy, qty: req.qty, price: 10, note: req.note),
    NewOrder(account: 'house', ref: 'first', symbol: req.symbol, side: buy, qty: 20, price: 30, note: 'day'),
    NewOrder(account: 'house', ref: 'first', symbol: req.symbol, side: buy, qty: req.qty2, price: req.price2, note: req.note2),
    Cancel(account: 'house', ref: req.ref2),
    Exposure(account: 'house'),
  ]));
  {{layer "rr"}}receive(out);
}

/// bookSweep has two accounts on one book, takes every order of the first one off and asks for what is left.
void bookSweep() {
  {{probe}}
  final out = Effects();
  final req = {{layer "ts"}}typed();
  final g = Gateway(out);
  {{layer "ss"}}serve(g, {{layer "ns"}}send(33, [
    Open(account: req.account, owner: 'desk one', tier: 0x50),
    Open(account: req.account2, owner: req.owner, tier: 0x50),
    NewOrder(account: req.account, ref: req.ref, symbol: req.symbol, side: buy, qty: req.qty, price: req.price, note: req.note),
    NewOrder(account: req.account2, ref: req.ref2, symbol: req.symbol, side: buy, qty: req.qty2, price: req.price2, note: req.note2),
    CancelAll(account: req.account),
    Depth(symbol: req.symbol, levels: 3),
    Exposure(account: req.account2),
  ]));
  {{layer "rs"}}receive(out);
}
