// The replies of the gateway, and how each is read back from the body of its frame.
import 'dart:typed_data';

import 'frame.dart';
import 'message.dart';

/// Says that an order is on the book, or has left it.
class Ack implements Message {
  final String ref;
  final int id;
  final int qty;
  final int price;

  Ack({required this.ref, required this.id, required this.qty, required this.price});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.{{layer "arf"}}text(ref, wRef);
    e.num32(id);
    e.{{layer "aqt"}}num32(qty);
    e.{{layer "apx"}}num32(price);
    return e.{{layer "afr"}}frame(tAck);
  }
}

/// Reads the body of an Ack frame, and gives null for a body that is too short.
Ack? parseAck(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Ack(
    {{layer "par"}}ref: r.text(wRef),
    id: r.num32(),
    {{layer "paq"}}qty: r.num32(),
    {{layer "pap"}}price: r.num32(),
  );
  return r.bad ? null : m;
}

/// Says why a request was refused.
class Reject implements Message {
  final String ref;
  final String text;

  Reject({required this.ref, required this.text});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.{{layer "rrf"}}text(ref, wRef);
    e.{{layer "rtx"}}text(text, wText);
    return e.{{layer "rfr"}}frame(tReject);
  }
}

/// Reads the body of a Reject frame, and gives null for a body that is too short.
Reject? parseReject(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Reject(
    {{layer "prr"}}ref: r.text(wRef),
    {{layer "prt"}}text: r.text(wText),
  );
  return r.bad ? null : m;
}

/// One price level of a depth answer.
class Level implements Message {
  final int side;
  final int price;
  final int qty;
  final int orders;

  Level({required this.side, required this.price, required this.qty, required this.orders});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.char(side);
    e.{{layer "lpx"}}num32(price);
    e.{{layer "lqt"}}num32(qty);
    e.num32(orders);
    return e.{{layer "lfr"}}frame(tLevel);
  }
}

/// Reads the body of a Level frame, and gives null for a body that is too short.
Level? parseLevel(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Level(
    side: r.char(),
    {{layer "plp"}}price: r.num32(),
    {{layer "plq"}}qty: r.num32(),
    orders: r.num32(),
  );
  return r.bad ? null : m;
}

/// Tells a member that an order has traded.
class Fill implements Message {
  final String ref;
  final String state;
  final int price;
  final int qty;

  Fill({required this.ref, required this.state, required this.price, required this.qty});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.{{layer "frf"}}text(ref, wRef);
    e.{{layer "fst"}}text(state, wState);
    e.{{layer "fpx"}}num32(price);
    e.{{layer "fqt"}}num32(qty);
    return e.{{layer "ffr"}}frame(tFill);
  }
}

/// Reads the body of a Fill frame, and gives null for a body that is too short.
Fill? parseFill(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Fill(
    {{layer "plr"}}ref: r.text(wRef),
    {{layer "pls"}}state: r.text(wState),
    {{layer "plx"}}price: r.num32(),
    {{layer "ply"}}qty: r.num32(),
  );
  return r.bad ? null : m;
}
