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

Stream<String> genflow_awaitfor_first_string(String a, String b) async* {
  p('fixture.dart:88:16 genflow_awaitfor_first_string');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string() async {
  p('fixture.dart:94:14 flow_awaitfor_first_string');
  final a = sourceString();
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genflow_awaitfor_second_string(String a, String b) async* {
  p('fixture.dart:110:16 genflow_awaitfor_second_string');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_second_string() async {
  p('fixture.dart:116:14 flow_awaitfor_second_string');
  final a = "c10";
  final b = sourceString();
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_second_string(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<String> genflow_awaitfor_cond_string(String a, String b) async* {
  p('fixture.dart:132:16 genflow_awaitfor_cond_string');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond_string() async {
  p('fixture.dart:138:14 flow_awaitfor_cond_string');
  final a = "c10";
  final b = "c20";
  final c = source();
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_cond_string(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Stream<int> genctrl_1(int a, int b) async* {
  p('fixture.dart:154:13 genctrl_1');
  yield a;
  yield b;
}

Future<void> ctrl_1() async {
  p('fixture.dart:160:14 ctrl_1');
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

Stream<String> genctrl_2(String a, String b) async* {
  p('fixture.dart:176:16 genctrl_2');
  yield a;
  yield b;
}

Future<void> ctrl_2() async {
  p('fixture.dart:182:14 ctrl_2');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = sourceString();
  var x = "";
  await for (final e in genctrl_2(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first': flow_awaitfor_first, 'flow_awaitfor_second': flow_awaitfor_second, 'flow_awaitfor_cond': flow_awaitfor_cond, 'flow_awaitfor_first_string': flow_awaitfor_first_string, 'flow_awaitfor_second_string': flow_awaitfor_second_string, 'flow_awaitfor_cond_string': flow_awaitfor_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
