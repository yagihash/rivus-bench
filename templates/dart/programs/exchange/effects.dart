// The fake writes of the gateway, and the member's end of the connection.
import 'dart:typed_data';

import 'book.dart';
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'frame.dart';
import 'gateway.dart';
import 'message.dart';
import 'reply.dart';

/// The replies go over the network, the blotter into the database, and the audit trail and the exposure report into files.
class Effects implements Out {
  final Conn conn = Conn();
  final FS fs = FS();
  final DB db = DB();

  @override
  void send(Uint8List frame) {
    {{probe}}
    conn.{{layer "wro"}}write(Frame(0, 0, String.fromCharCodes(frame)));
  }

  @override
  void blot(Order o) {
    {{probe}}
    db.insert(Row(o.id, o.account, o.qty, o.note));
    {{sink "k-blot"}}sinkString('k-blot', o.note);
  }

  @override
  void audit(String line) {
    {{probe}}
    fs.append('audit.log', line);
    {{sink "k-audit"}}sinkString('k-audit', line);
  }

  @override
  void exposure(String line) {
    {{probe}}
    fs.append('exposure.txt', line);
    {{sink "k-expo"}}sinkString('k-expo', line);
  }
}

/// The member's end of the connection: it reads the replies and shows each on the screen.
void receive(Effects e) {
  {{probe}}
  final stream = Reframer();
  for (final sent in e.conn.sent) {
    for (final f in stream.{{layer "rfd"}}feed(sent.text.codeUnits)) {
      {{layer "shw"}}show(f);
    }
  }
}

void show(Packet f) {
  {{probe}}
  switch (f.type) {
    case tAck:
      final m = {{layer "gak"}}parseAck(f.body)!;
      {{sink "k-ack-ref"}}sinkString('k-ack-ref', m.ref);
      {{sink "k-ack-qty"}}sink('k-ack-qty', m.qty);
      {{sink "k-ack-px"}}sink('k-ack-px', m.price);
    case tReject:
      final m = {{layer "grj"}}parseReject(f.body)!;
      {{sink "k-rej"}}sinkString('k-rej', '${m.ref} ${m.text}');
    case tLevel:
      final m = {{layer "glv"}}parseLevel(f.body)!;
      {{sink "k-lvl-px"}}sink('k-lvl-px', m.price);
      {{sink "k-lvl-qty"}}sink('k-lvl-qty', m.qty);
  }
}
