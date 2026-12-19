import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

// The stream is made by calling ainner and passed in; its body runs when aouter's yield* listens.
Stream<int> ainner(int n) async* {
  p('fixture.dart:6:13 ainner');
  t(2);
  yield n;
}

Stream<int> aouter(Stream<int> s) async* {
  p('fixture.dart:12:13 aouter');
  t(3);
  yield* s;
  t(4);
}

Future<void> fixture() async {
  p('fixture.dart:19:14 fixture');
  t(1);
  var s = ainner(1);
  await for (var x in aouter(s)) {
    t(5);
  }
  t(9);
}
