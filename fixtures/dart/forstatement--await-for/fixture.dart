import 'package:rivus_bench_rt/rt.dart';

// Only orders the language fixes: one isolate, and each future is awaited in turn.

Future<void> fixture() async {
  p('fixture.dart:5:14 fixture');
  t(1);
  var s = Stream<int>.fromIterable([1, 2]);
  await for (var x in s) {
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

Stream<int> genflow_awaitfor_first(int a, int b) async* {
  p('fixture.dart:22:13 genflow_awaitfor_first');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first() async {
  p('fixture.dart:28:14 flow_awaitfor_first');
  final a = source();
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_second(int a, int b) async* {
  p('fixture.dart:44:13 genflow_awaitfor_second');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_second() async {
  p('fixture.dart:50:14 flow_awaitfor_second');
  final a = 10;
  final b = source();
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_second(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genflow_awaitfor_cond(int a, int b) async* {
  p('fixture.dart:66:13 genflow_awaitfor_cond');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond() async {
  p('fixture.dart:72:14 flow_awaitfor_cond');
  final a = 10;
  final b = 20;
  final c = source();
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Stream<int> genctrl_1(int a, int b) async* {
  p('fixture.dart:88:13 genctrl_1');
  yield a;
  yield b;
}

Future<void> ctrl_1() async {
  p('fixture.dart:94:14 ctrl_1');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = source();
  var x = 0;
  await for (final e in genctrl_1(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first': flow_awaitfor_first, 'flow_awaitfor_second': flow_awaitfor_second, 'flow_awaitfor_cond': flow_awaitfor_cond, 'ctrl_1': ctrl_1};
