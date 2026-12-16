// The log of what was done to the file system: a first-in first-out list of records and a cursor that reads them back. A journal is an
// interface with two implementations: the one in a database, which replays to the journal sink, and the one in memory, which replays to the
// export.
import 'model.dart';

/// One thing that was done: an operation and the name it was done to.
class Record {
  final String op;
  final String name;

  Record(this.op, this.name) {
    {{probe}}
  }
}

/// Keeps records in the order they were appended.
abstract interface class Journal {
  void append(Record r);
  Record next();
  void replay(Out out);
}

class DbJournal implements Journal {
  final List<Record> recs = [];
  int pos = 0;

  @override
  void append(Record r) {
    {{probe}}
    recs.add(r);
  }

  /// The record at the cursor; the cursor moves on.
  @override
  Record next() {
    {{probe}}
    final r = recs[pos];
    pos++;
    return r;
  }

  @override
  void replay(Out out) {
    {{probe}}
    while (pos < recs.length) {
      final r = {{layer "jrn"}}next();
      out.{{layer "jrj"}}journal(r.op + ' ' + r.name);
    }
  }
}

/// Makes a journal that lives in a database.
Journal newDB() {
  {{probe}}
  return DbJournal();
}

class MemJournal implements Journal {
  final List<Record> recs = [];

  @override
  void append(Record r) {
    {{probe}}
    recs.add(r);
  }

  @override
  Record next() {
    {{probe}}
    return recs.removeAt(0);
  }

  @override
  void replay(Out out) {
    {{probe}}
    while (recs.isNotEmpty) {
      final r = next();
      out.export(r.op + ' ' + r.name);
    }
  }
}

/// Makes a journal that lives in memory.
Journal newMem() {
  {{probe}}
  return MemJournal();
}
