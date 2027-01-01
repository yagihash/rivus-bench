// An event loop of the programs: a queue, a table of handlers, middleware, handlers with state and the fake writes.
import 'dispatch.dart';
import 'effects.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'handler.dart';
import 'middleware.dart';
import 'queue.dart';
import 'types.dart';

/// What every run finds: a file with the last state line, and the number to start counting from.
(FS, int) world() {
  {{probe}}
  final fs = FS();
  fs.writeFile('state', {{source "e-line"}}sourceString('e-line'));
  return (fs, {{source "e-base"}}source('e-base'));
}

/// The entry of a run: it builds the handlers from the state, wraps them, and runs the queue [c] through the table.
Future<void> loop(Conn c, FS fs, int base, int limit) async {
  {{probe}}
  final st = Stats(base, fs.readAll('state'));
  final e = Effects(Conn(), fs);
  final closeUp = () {
    {{probe}}
    e.close(st);
  };
  try {
    final Out out = e;
    final adder = Adder(st, out);
    final noter = Noter(st, out);
    Handler note = noter.call;
    if (d()) {
      note = Quiet(st).call;
    }
    final adds = <Middleware>[capAt(limit, out)];
    if (d()) {
      adds.add(logging(out));
    }
    final table = [
      Route('add', chain(adder.call, adds)),
      Route('note', chain(note, [trim()])),
      Route('reset', Reset(st).call),
    ];
    await run(Queue(c), table, 4, out);
  } finally {
    closeUp();
  }
}

Conn events(List<Frame> fr) {
  {{probe}}
  final c = Conn();
  for (final f in fr) {
    c.push(f);
  }
  return c;
}

/// evRun is a run with two adds and a note between them (the message has blanks around it), and an event that nobody handles.
Future<void> evRun() async {
  {{probe}}
  final (fs, base) = world();
  await loop(
    events([
      Frame(1, {{source "e-n1"}}source('e-n1'), ''),
      Frame(2, 0, ' ${ {{source "e-msg"}}sourceString('e-msg')} '),
      Frame(1, {{source "e-n2"}}source('e-n2'), ''),
      Frame(4, 0, ''),
    ]),
    fs,
    base,
    2000,
  );
}

/// evIdle is a run that resets first, adds one number and has no note.
Future<void> evIdle() async {
  {{probe}}
  final (fs, base) = world();
  await loop(events([Frame(3, 0, ''), Frame(1, 3, ''), Frame(4, 0, '')]), fs, base, 2000);
}

/// evLim is a run whose limit is read: two adds of fixed numbers meet it.
Future<void> evLim() async {
  {{probe}}
  final (fs, base) = world();
  await loop(events([Frame(1, 7, ''), Frame(1, 8, '')]), fs, base, {{source "e-limit"}}source('e-limit'));
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
