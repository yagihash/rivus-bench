import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// yield* hands over to another generator: its values are the outer ones, its body runs inside the outer iteration.
Iterable<int> inner(int n) sync* {
  p('fixture.dart:6:15 inner');
  t(3);
  yield n;
  if (d()) {
    t(4);
    yield n + 1;
  }
}

Iterable<int> outer(int n) sync* {
  p('fixture.dart:16:15 outer');
  t(2);
  yield* inner(n);
  t(5);
  yield* [n, n];
  t(6);
}

Stream<int> ainner(int n) async* {
  p('fixture.dart:25:13 ainner');
  t(7);
  yield n;
}

Stream<int> aouter(int n) async* {
  p('fixture.dart:31:13 aouter');
  yield* ainner(n);
  t(8);
}

Future<void> fixture() async {
  p('fixture.dart:37:14 fixture');
  t(1);
  var o = outer(1);
  var l = o.toList();
  var a = aouter(1);
  var m = await a.toList();
  t(10 + l.length + m.length);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_yield_star_value() {
  p('fixture.dart:49:6 flow_yield_star_value');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:51:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:55:17 outer');
    yield* inner(v);
  }
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:68:6 ctrl_1');
  Iterable<int> inner(int v) sync* {
    p('fixture.dart:70:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('fixture.dart:74:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in outer(a)) {
    r = x;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_star_value': flow_yield_star_value, 'ctrl_1': ctrl_1};
