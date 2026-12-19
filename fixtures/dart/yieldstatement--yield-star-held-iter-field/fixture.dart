import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Iterable<int> inner(int n) sync* {
  p('fixture.dart:5:15 inner');
  t(2);
  yield n;
}

class Holder {
  final Iterable<int> it;
  Holder(this.it);

  Iterable<int> outer() sync* {
    p('fixture.dart:15:17 outer');
    t(3);
    yield* this.it;
    t(4);
  }
}

void fixture() {
  p('fixture.dart:23:6 fixture');
  t(1);
  var it = inner(1);
  var h = Holder(it);
  for (var x in h.outer()) {
    t(5);
  }
  t(9);
}
