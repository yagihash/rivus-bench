// A request handler of the programs: decode, validate, service, repository, answer, audit.
import 'audit.dart';
import 'decode.dart';
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'repo.dart';
import 'respond.dart';
import 'service.dart';
import 'types.dart';
import 'validate.dart';

/// What every request finds: a database with one row and a file with one line of notes.
(DB, FS) world() {
  {{probe}}
  final db = DB();
  db.insert(Row({{source "r-key"}}source('r-key'), 'seed', 1, ''));
  final fs = FS();
  fs.writeFile('notes', {{source "r-line"}}sourceString('r-line'));
  return (db, fs);
}

/// A request on a connection: a header frame and a body frame, in the wrong order when [swap] is set.
Conn request(int id, bool swap) {
  {{probe}}
  final c = Conn();
  final tag = {{source "r-hdr"}}sourceString('r-hdr');
  final h = Frame(1, id, ' $tag');
  final b = Frame(2, {{source "r-qty"}}source('r-qty'), {{source "r-name"}}sourceString('r-name'));
  for (final f in swap ? [b, h] : [h, b]) {
    c.push(f);
  }
  return c;
}

/// The entry of a request: decode, validate, run the service, answer, audit.
void serve(Conn c, DB db, FS fs) {
  {{probe}}
  final out = Conn();
  final r = {{layer "dec"}}decode(c);
  final Result res;
  if (r == null) {
    res = Result(400, 'bad frame');
  } else {
    final bad = validate(r);
    if (bad != null) {
      res = Result(bad.status, bad.text);
    } else {
      final repo = Repo(db, () {
        {{probe}}
        final row = db.scan().last;
        {{sink "k-qty"}}sink('k-qty', row.qty);
        {{sink "k-name"}}sinkString('k-name', row.name);
      });

      final svc = makeService(repo, fs, d());
      res = svc.{{layer "svc"}}handle(r);
    }
  }
  respond(out, res);
  audit(fs, r ?? Request.none(), res);
}

/// reqOk is a request with a new id; reqUpd names the key of the seed row, read back from the database; reqBad sends the frames in the
/// wrong order.
void reqOk() {
  {{probe}}
  final (db, fs) = world();
  serve(request({{source "r-id"}}source('r-id'), false), db, fs);
}

void reqUpd() {
  {{probe}}
  final (db, fs) = world();
  final seed = db.scan()[0];
  final c = Conn();
  c.push(Frame(1, seed.key, 't1'));
  c.push(Frame(2, 3, 'bolt'));
  serve(c, db, fs);
}

void reqBad() {
  {{probe}}
  final (db, fs) = world();
  serve(request(7, true), db, fs);
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
