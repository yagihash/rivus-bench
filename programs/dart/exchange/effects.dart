// The fake writes of the gateway, and the member's end of the connection.
import 'dart:typed_data';

import 'book.dart';
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'frame.dart';
import 'gateway.dart';
import 'ledger.dart';
import 'message.dart';
import 'reply.dart';

/// The replies go over the network, the blotter and the journal into the database, and the audit trail, the exposure
/// report, the tape and the settlement into files.
class Effects implements Out {
  final Conn conn = Conn();
  final FS fs = FS();
  final DB db = DB();

  @override
  void send(Uint8List frame) {
    
    conn.write(Frame(0, 0, String.fromCharCodes(frame)));
  }

  @override
  void blot(Order o) {
    
    db.insert(Row(o.id, o.account, o.qty, o.note));
    sinkString('k-blot', o.note);
  }

  @override
  void audit(String line) {
    
    fs.append('audit.log', line);
    sinkString('k-audit', line);
  }

  @override
  void exposure(String line) {
    
    fs.append('exposure.txt', line);
    sinkString('k-expo', line);
  }

  @override
  void post(Entry entry) {
    
    db.insert(Row(entry.seq, entry.account, entry.amount, entry.memo));
    sinkString('k-led-acct', '${entry.account} ${entry.asset}');
    sink('k-led-amt', entry.amount);
    sinkString('k-led-memo', entry.memo);
  }

  @override
  void printLine(String line) {
    
    fs.append('tape.csv', line);
    sinkString('k-tape', line);
  }

  @override
  void settle(String line) {
    
    fs.append('settlement.txt', line);
    sinkString('k-net', line);
  }
}

/// The member's end of the connection: it reads the replies and shows each on the screen.
void receive(Effects e) {
  
  final stream = Reframer();
  for (final sent in e.conn.sent) {
    for (final f in stream.feed(sent.text.codeUnits)) {
      show(f);
    }
  }
}

void show(Packet f) {
  
  switch (f.type) {
    case tAck:
      final m = parseAck(f.body)!;
      sinkString('k-ack-ref', m.ref);
      sink('k-ack-qty', m.qty);
      sink('k-ack-px', m.price);
    case tReject:
      final m = parseReject(f.body)!;
      sinkString('k-rej', '${m.ref} ${m.text}');
    case tLevel:
      final m = parseLevel(f.body)!;
      sink('k-lvl-px', m.price);
      sink('k-lvl-qty', m.qty);
    case tFill:
      final m = parseFill(f.body)!;
      sinkString('k-fill-ref', m.ref);
      sinkString('k-fill-st', m.state);
      sink('k-fill-px', m.price);
      sink('k-fill-qty', m.qty);
  }
}
