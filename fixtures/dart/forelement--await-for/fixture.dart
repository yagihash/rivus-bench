import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

int m2() {
  p('fixture.dart:5:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:11:5 m3');
  t(3);
  return 3;
}

Future<void> fixture() async {
  p('fixture.dart:17:14 fixture');
  t(1);
  var s = Stream<int>.fromIterable([1, 2]);
  final l = [await for (var x in s)
        if (d())
          m2() + x,
    m3(),
  ];
  t(10 + l.length);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genvflow_await_for_elem(int v) async* {
  p('fixture.dart:31:13 genvflow_await_for_elem');
  yield v;
}

Future<void> flow_await_for_elem() async {
  p('fixture.dart:36:14 flow_await_for_elem');
  final u = 20;
  final a = source();
  final l = [await for (final x in genvflow_await_for_elem(a)) x];
  sink(l[0]);
}

Stream<int> genvctrl_1(int v) async* {
  p('fixture.dart:44:13 genvctrl_1');
  yield v;
}

Future<void> ctrl_1() async {
  p('fixture.dart:49:14 ctrl_1');
  final u = source();
  final a = 10;
  final l = [await for (final x in genvctrl_1(a)) x];
  sink(l[0]);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem': flow_await_for_elem, 'ctrl_1': ctrl_1};
