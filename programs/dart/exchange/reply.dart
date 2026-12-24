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
    
    final e = Encoder();
    e.text(ref, wRef);
    e.num32(id);
    e.num32(qty);
    e.num32(price);
    return e.frame(tAck);
  }
}

/// Reads the body of an Ack frame, and gives null for a body that is too short.
Ack? parseAck(Uint8List body) {
  
  final r = Decoder(body);
  final m = Ack(
    ref: r.text(wRef),
    id: r.num32(),
    qty: r.num32(),
    price: r.num32(),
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
    
    final e = Encoder();
    e.text(ref, wRef);
    e.text(text, wText);
    return e.frame(tReject);
  }
}

/// Reads the body of a Reject frame, and gives null for a body that is too short.
Reject? parseReject(Uint8List body) {
  
  final r = Decoder(body);
  final m = Reject(
    ref: r.text(wRef),
    text: r.text(wText),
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
    
    final e = Encoder();
    e.char(side);
    e.num32(price);
    e.num32(qty);
    e.num32(orders);
    return e.frame(tLevel);
  }
}

/// Reads the body of a Level frame, and gives null for a body that is too short.
Level? parseLevel(Uint8List body) {
  
  final r = Decoder(body);
  final m = Level(
    side: r.char(),
    price: r.num32(),
    qty: r.num32(),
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
    
    final e = Encoder();
    e.text(ref, wRef);
    e.text(state, wState);
    e.num32(price);
    e.num32(qty);
    return e.frame(tFill);
  }
}

/// Reads the body of a Fill frame, and gives null for a body that is too short.
Fill? parseFill(Uint8List body) {
  
  final r = Decoder(body);
  final m = Fill(
    ref: r.text(wRef),
    state: r.text(wState),
    price: r.num32(),
    qty: r.num32(),
  );
  return r.bad ? null : m;
}
