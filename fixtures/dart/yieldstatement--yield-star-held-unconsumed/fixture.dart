import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// Control: the held stream and iterable are passed to the outer generators, which are never consumed.
Iterable<int> inner(int n) sync* {
  p('fixture.dart:6:15 inner');
  t(2);
  yield n;
}

Iterable<int> outer(Iterable<int> it) sync* {
  p('fixture.dart:12:15 outer');
  t(3);
  yield* it;
}

Stream<int> ainner(int n) async* {
  p('fixture.dart:18:13 ainner');
  t(4);
  yield n;
}

Stream<int> aouter(Stream<int> s) async* {
  p('fixture.dart:24:13 aouter');
  t(5);
  yield* s;
}

void fixture() {
  p('fixture.dart:30:6 fixture');
  t(1);
  var it = inner(1);
  var o = outer(it);
  var s = ainner(1);
  var a = aouter(s);
  t(9);
}
