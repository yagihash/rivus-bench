// The requests that the members send, and how each is read back from the body of its frame.
import 'dart:typed_data';

import 'frame.dart';

// The frame types: capitals go to the gateway, small letters come back.
const tOpen = 0x4f; // O
const tNew = 0x4e; // N
const tModify = 0x4d; // M
const tCancel = 0x43; // C
const tCancelAll = 0x4b; // K
const tDepth = 0x44; // D
const tExposure = 0x45; // E
const tClose = 0x5a; // Z
const tAck = 0x61; // a
const tReject = 0x72; // r
const tLevel = 0x76; // v
const tFill = 0x66; // f

// The widths of the text fields.
const wAccount = 8;
const wOwner = 16;
const wRef = 12;
const wSymbol = 8;
const wNote = 16;
const wText = 64;
const wDay = 12;
const wState = 8;

/// Anything that can be put on the wire.
abstract interface class Message {
  Uint8List encode();
}

/// Asks for a trading account.
class Open implements Message {
  final String account;
  final String owner;
  final int tier;

  Open({required this.account, required this.owner, required this.tier});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(account, wAccount);
    e.{{layer "oow"}}text(owner, wOwner);
    e.char(tier);
    return e.{{layer "ofr"}}frame(tOpen);
  }
}

/// Reads the body of an Open frame, and gives null for a body that is too short.
Open? parseOpen(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Open(
    account: r.text(wAccount),
    {{layer "poo"}}owner: r.text(wOwner),
    tier: r.char(),
  );
  return r.bad ? null : m;
}

/// Asks to put a limit order on the book.
class NewOrder implements Message {
  final String account;
  final String ref;
  final String symbol;
  final int side;
  final int qty;
  final int price;
  final String note;

  NewOrder({required this.account, required this.ref, required this.symbol, required this.side, required this.qty, required this.price, required this.note});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.{{layer "nac"}}text(account, wAccount);
    e.{{layer "nrf"}}text(ref, wRef);
    e.text(symbol, wSymbol);
    e.char(side);
    e.{{layer "nqt"}}num32(qty);
    e.{{layer "npx"}}num32(price);
    e.{{layer "nnt"}}text(note, wNote);
    return e.{{layer "nfr"}}frame(tNew);
  }
}

/// Reads the body of a NewOrder frame, and gives null for a body that is too short.
NewOrder? parseNew(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = NewOrder(
    {{layer "pna"}}account: r.text(wAccount),
    {{layer "pnr"}}ref: r.text(wRef),
    symbol: r.text(wSymbol),
    side: r.char(),
    {{layer "pnq"}}qty: r.num32(),
    {{layer "pnp"}}price: r.num32(),
    {{layer "pnn"}}note: r.text(wNote),
  );
  return r.bad ? null : m;
}

/// Changes the quantity and the price of a resting order.
class Modify implements Message {
  final String account;
  final String ref;
  final int qty;
  final int price;

  Modify({required this.account, required this.ref, required this.qty, required this.price});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(account, wAccount);
    e.text(ref, wRef);
    e.{{layer "mqt"}}num32(qty);
    e.num32(price);
    return e.{{layer "mfr"}}frame(tModify);
  }
}

/// Reads the body of a Modify frame, and gives null for a body that is too short.
Modify? parseModify(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Modify(
    account: r.text(wAccount),
    ref: r.text(wRef),
    {{layer "pmq"}}qty: r.num32(),
    price: r.num32(),
  );
  return r.bad ? null : m;
}

/// Takes one resting order off the book.
class Cancel implements Message {
  final String account;
  final String ref;

  Cancel({required this.account, required this.ref});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(account, wAccount);
    e.{{layer "crf"}}text(ref, wRef);
    return e.{{layer "cfr"}}frame(tCancel);
  }
}

/// Reads the body of a Cancel frame, and gives null for a body that is too short.
Cancel? parseCancel(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Cancel(
    account: r.text(wAccount),
    {{layer "pcr"}}ref: r.text(wRef),
  );
  return r.bad ? null : m;
}

/// Takes every resting order of an account off the books.
class CancelAll implements Message {
  final String account;

  CancelAll({required this.account});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(account, wAccount);
    return e.frame(tCancelAll);
  }
}

/// Reads the body of a CancelAll frame, and gives null for a body that is too short.
CancelAll? parseCancelAll(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = CancelAll(
    account: r.text(wAccount),
  );
  return r.bad ? null : m;
}

/// Asks for the best price levels of a symbol.
class Depth implements Message {
  final String symbol;
  final int levels;

  Depth({required this.symbol, required this.levels});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(symbol, wSymbol);
    e.num32(levels);
    return e.frame(tDepth);
  }
}

/// Reads the body of a Depth frame, and gives null for a body that is too short.
Depth? parseDepth(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Depth(
    symbol: r.text(wSymbol),
    levels: r.num32(),
  );
  return r.bad ? null : m;
}

/// Asks for the open value of an account.
class Exposure implements Message {
  final String account;

  Exposure({required this.account});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.text(account, wAccount);
    return e.frame(tExposure);
  }
}

/// Reads the body of an Exposure frame, and gives null for a body that is too short.
Exposure? parseExposure(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Exposure(
    account: r.text(wAccount),
  );
  return r.bad ? null : m;
}

/// Asks for the settlement of the day.
class Close implements Message {
  final String day;

  Close({required this.day});

  @override
  Uint8List encode() {
    {{probe}}
    final e = Encoder();
    e.{{layer "cdy"}}text(day, wDay);
    return e.{{layer "kfr"}}frame(tClose);
  }
}

/// Reads the body of a Close frame, and gives null for a body that is too short.
Close? parseClose(Uint8List body) {
  {{probe}}
  final r = Decoder(body);
  final m = Close(
    {{layer "pdy"}}day: r.text(wDay),
  );
  return r.bad ? null : m;
}
