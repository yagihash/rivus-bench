// What the members type in, and the way it goes over a fake connection to the gateway.
import 'fakes/net.dart';
import 'gateway.dart';
import 'message.dart';

/// What the members type in: its fields are the sources.
class Input {
  final String account;
  final String account2;
  final String owner;
  final String symbol;
  final String ref;
  final String ref2;
  final String note;
  final String note2;
  final int qty;
  final int qty2;
  final int price;
  final int price2;
  final String day;

  Input({
    required this.account,
    required this.account2,
    required this.owner,
    required this.symbol,
    required this.ref,
    required this.ref2,
    required this.note,
    required this.note2,
    required this.qty,
    required this.qty2,
    required this.price,
    required this.price2,
    required this.day,
  });
}

Input typed() {
  {{probe}}
  return Input(
    account: {{source "s-acct"}}sourceString('s-acct'),
    account2: {{source "s-acct2"}}sourceString('s-acct2'),
    owner: {{source "s-owner"}}sourceString('s-owner'),
    symbol: {{source "s-sym"}}sourceString('s-sym'),
    ref: {{source "s-ref"}}sourceString('s-ref'),
    ref2: {{source "s-ref2"}}sourceString('s-ref2'),
    note: {{source "s-note"}}sourceString('s-note'),
    note2: {{source "s-note2"}}sourceString('s-note2'),
    qty: {{source "s-qty"}}source('s-qty'),
    qty2: {{source "s-qty2"}}source('s-qty2'),
    price: {{source "s-px"}}source('s-px'),
    price2: {{source "s-px2"}}source('s-px2'),
    day: {{source "s-wday"}}sourceString('s-wday'),
  );
}

/// Writes the messages as one byte stream, cut into chunks of the given size.
Conn send(int size, List<Message> messages) {
  {{probe}}
  var stream = <int>[];
  for (final m in messages) {
    {{layer "join"}}stream.addAll(m.{{layer "enc"}}encode());
  }
  final c = Conn();
  while (stream.length > size) {
    c.{{layer "chunk"}}push(Frame(0, 0, String.fromCharCodes(stream, 0, size)));
    stream = stream.sublist(size);
  }
  c.push(Frame(0, 0, String.fromCharCodes(stream)));
  return c;
}

/// Hands the chunks of the connection to the gateway.
void serve(Gateway g, Conn c) {
  {{probe}}
  for (var f = c.read(); f.kind >= 0 && f.text.isNotEmpty; f = c.read()) {
    g.{{layer "recv"}}receive(f.text.codeUnits);
  }
}
