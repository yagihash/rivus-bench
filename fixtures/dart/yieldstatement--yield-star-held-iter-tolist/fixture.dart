import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Iterable<int> inner(int n) sync* {
  p('fixture.dart:5:15 inner');
  t(2);
  yield n;
}

Iterable<int> outer(Iterable<int> it) sync* {
  p('fixture.dart:11:15 outer');
  t(3);
  yield* it;
  t(4);
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  var it = inner(1);
  var o = outer(it);
  var l = o.toList();
  t(10 + l.length);
}
