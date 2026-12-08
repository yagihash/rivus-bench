// A batch pipeline of the programs of docs/G15-PLAN.md §1: ingest, generic stages, fan-out to receivers, aggregate, store and push.
import 'aggregate.dart';
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'fanout.dart';
import 'ingest.dart';
import 'push.dart';
import 'stage.dart';
import 'stages.dart';
import 'store.dart';
import 'types.dart';

/// What every batch finds: a database with one row, and a file of tags.
(DB, FS) world() {
  {{probe}}
  final db = DB();
  db.insert(Row({{source "p-key"}}source('p-key'), 'seed', 1, ''));
  final fs = FS();
  fs.writeFile('tags', {{source "p-tag"}}sourceString('p-tag'));
  return (db, fs);
}

/// A batch on a connection: a header, two records and a bonus, with the header last when [swap] is set.
Conn batch(int id, bool swap) {
  {{probe}}
  final c = Conn();
  final h = Frame(1, id, {{source "p-hdr"}}sourceString('p-hdr'));
  final r1 = Frame(2, {{source "p-qty"}}source('p-qty'), {{source "p-name"}}sourceString('p-name'));
  final r2 = Frame(2, 4, ' bolt ');
  final bonus = Frame(3, {{source "p-bonus"}}source('p-bonus'), '');
  for (final f in swap ? [r1, r2, h, bonus] : [h, r1, r2, bonus]) {
    c.push(f);
  }
  return c;
}

/// The entry of a batch: ingest, run every record through the stages, fan out, aggregate and push.
void run(Conn c, DB db, FS fs, Conn net) {
  {{probe}}
  final b = {{layer "ing"}}ingest(c) ?? Batch([], 0);
  final stages = makeStages(fs.readAll('tags'), d());
  final out = <Rec>[];
  for (final r in b.recs) {
    out.add(stages.run(r));
  }
  final tally = Tally(db.scan()[0].key);
  final rxs = <Receiver>[StoreRx(db), tally];
  fanout(rxs, out);
  final bump = Pipe<int>([bumpStage()]).run(b.bonus);
  push(net, tally.finish(bump));
}

/// batchOk is a well-formed batch; batchBad has its header after the records, so ingest refuses it.
void batchOk() {
  {{probe}}
  final (db, fs) = world();
  run(batch({{source "p-id"}}source('p-id'), false), db, fs, Conn());
}

void batchBad() {
  {{probe}}
  final (db, fs) = world();
  run(batch(7, true), db, fs, Conn());
}
