import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Stream<int> ainner(int n) async* {
  p('fixture.dart:5:13 ainner');
  t(2);
  yield n;
}

class Holder {
  final Stream<int> s;
  Holder(this.s);

  Stream<int> aouter() async* {
    p('fixture.dart:15:15 aouter');
    t(3);
    yield* this.s;
    t(4);
  }
}

Future<void> fixture() async {
  p('fixture.dart:23:14 fixture');
  t(1);
  var s = ainner(1);
  var h = Holder(s);
  await for (var x in h.aouter()) {
    t(5);
  }
  t(9);
}
