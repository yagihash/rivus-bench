import '../../../harness/rt/dart/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Iterable<int> gen(int n) sync* {
  p('fixture.dart:5:15 gen');
  yield n;
  t(2);
  if (d()) {
    yield n + 1;
    t(3);
  }
}

Stream<int> agen(int n) async* {
  p('fixture.dart:15:13 agen');
  yield n;
  t(4);
  if (d()) {
    yield n + 1;
    t(5);
  }
}

Future<void> fixture() async {
  p('fixture.dart:25:14 fixture');
  t(1);
  for (var x in gen(1)) {
    t(6);
  }
  await for (var y in agen(1)) {
    t(7);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_yield_value() {
  p('fixture.dart:39:6 flow_yield_value');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:41:17 gen');
    yield v;
  }
  final a = source();
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:54:6 ctrl_1');
  Iterable<int> gen(int v) sync* {
    p('fixture.dart:56:17 gen');
    yield v;
  }
  final a = 10;
  final u = source();
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_yield_value': flow_yield_value, 'ctrl_1': ctrl_1};
