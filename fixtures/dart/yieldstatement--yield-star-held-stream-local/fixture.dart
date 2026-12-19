import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Stream<int> ainner(int n) async* {
  p('fixture.dart:5:13 ainner');
  t(2);
  yield n;
}

Stream<int> aouter(int n) async* {
  p('fixture.dart:11:13 aouter');
  var s = ainner(n);
  t(3);
  yield* s;
  t(4);
}

Future<void> fixture() async {
  p('fixture.dart:19:14 fixture');
  t(1);
  await for (var x in aouter(1)) {
    t(5);
  }
  t(9);
}
