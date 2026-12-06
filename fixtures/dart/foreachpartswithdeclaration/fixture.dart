import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final xs = [1, 2];
  for (final x in xs) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_await_for_elem(int v) async* {
  p('fixture.dart:20:13 genflow_await_for_elem');
  yield v;
}

Future<void> flow_await_for_elem() async {
  p('fixture.dart:25:14 flow_await_for_elem');
  final a = source();
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> genflow_await_for_elem_string(String v) async* {
  p('fixture.dart:36:16 genflow_await_for_elem_string');
  yield v;
}

Future<void> flow_await_for_elem_string() async {
  p('fixture.dart:41:14 flow_await_for_elem_string');
  final a = sourceString();
  final u = "c20";
  var r = "";
  await for (final x in genflow_await_for_elem_string(a)) {
    r = x;
  }
  sinkString(r);
}

Stream<int> genctrl_1(int v) async* {
  p('fixture.dart:52:13 genctrl_1');
  yield v;
}

Future<void> ctrl_1() async {
  p('fixture.dart:57:14 ctrl_1');
  final a = 10;
  final u = source();
  var r = 0;
  await for (final x in genctrl_1(a)) {
    r = x;
  }
  sink(r);
}

Stream<String> genctrl_2(String v) async* {
  p('fixture.dart:68:16 genctrl_2');
  yield v;
}

Future<void> ctrl_2() async {
  p('fixture.dart:73:14 ctrl_2');
  final a = "c10";
  final u = sourceString();
  var r = "";
  await for (final x in genctrl_2(a)) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_await_for_elem': flow_await_for_elem, 'flow_await_for_elem_string': flow_await_for_elem_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
