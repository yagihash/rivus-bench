import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Stream<int> genflow_awaitfor_first__await(int a, int b) async* {
  p('fixture.dart:11:13 genflow_awaitfor_first__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__await() async {
  p('fixture.dart:33:14 flow_awaitfor_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Stream<int> genflow_awaitfor_first__then(int a, int b) async* {
  p('fixture.dart:39:13 genflow_awaitfor_first__then');
  yield a;
  yield b;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_first__then() async {
  p('fixture.dart:61:14 flow_awaitfor_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Stream<int> genflow_awaitfor_first__awaitfor(int a, int b) async* {
  p('fixture.dart:68:13 genflow_awaitfor_first__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__awaitfor() async {
  p('fixture.dart:74:14 flow_awaitfor_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_first__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<int> genflow_awaitfor_cond__await(int a, int b) async* {
  p('fixture.dart:94:13 genflow_awaitfor_cond__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:100:14 ctxAwaitI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__await() async {
  p('fixture.dart:116:14 flow_awaitfor_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Stream<int> genflow_awaitfor_cond__then(int a, int b) async* {
  p('fixture.dart:122:13 genflow_awaitfor_cond__then');
  yield a;
  yield b;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:128:14 ctxThenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> flow_awaitfor_cond__then() async {
  p('fixture.dart:144:14 flow_awaitfor_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Stream<int> genflow_awaitfor_cond__awaitfor(int a, int b) async* {
  p('fixture.dart:151:13 genflow_awaitfor_cond__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__awaitfor() async {
  p('fixture.dart:157:14 flow_awaitfor_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    var x = 0;
    await for (final e in genflow_awaitfor_cond__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<int> genctrl_1__await(int a, int b) async* {
  p('fixture.dart:177:13 genctrl_1__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:183:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:199:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Stream<int> genctrl_1__then(int a, int b) async* {
  p('fixture.dart:205:13 genctrl_1__then');
  yield a;
  yield b;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:211:14 ctxThenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Stream<int> genctrl_1__awaitfor(int a, int b) async* {
  p('fixture.dart:234:13 genctrl_1__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:240:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    var x = 0;
    await for (final e in genctrl_1__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(x);
  }
}

Stream<String> genflow_awaitfor_first_string__await(String a, String b) async* {
  p('fixture.dart:260:16 genflow_awaitfor_first_string__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__await() async {
  p('fixture.dart:282:14 flow_awaitfor_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Stream<String> genflow_awaitfor_first_string__then(String a, String b) async* {
  p('fixture.dart:288:16 genflow_awaitfor_first_string__then');
  yield a;
  yield b;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:294:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  var x = "";
  await for (final e in genflow_awaitfor_first_string__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> flow_awaitfor_first_string__then() async {
  p('fixture.dart:310:14 flow_awaitfor_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Stream<String> genflow_awaitfor_first_string__awaitfor(String a, String b) async* {
  p('fixture.dart:317:16 genflow_awaitfor_first_string__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first_string__awaitfor() async {
  p('fixture.dart:323:14 flow_awaitfor_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    var x = "";
    await for (final e in genflow_awaitfor_first_string__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

Stream<String> genctrl_2__await(String a, String b) async* {
  p('fixture.dart:343:16 genctrl_2__await');
  yield a;
  yield b;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:349:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__await(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:365:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Stream<String> genctrl_2__then(String a, String b) async* {
  p('fixture.dart:371:16 genctrl_2__then');
  yield a;
  yield b;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  var x = "";
  await for (final e in genctrl_2__then(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:393:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Stream<String> genctrl_2__awaitfor(String a, String b) async* {
  p('fixture.dart:400:16 genctrl_2__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:406:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    var x = "";
    await for (final e in genctrl_2__awaitfor(a, b)) {
      x = e;
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__await': flow_awaitfor_first__await, 'flow_awaitfor_first__then': flow_awaitfor_first__then, 'flow_awaitfor_first__awaitfor': flow_awaitfor_first__awaitfor, 'flow_awaitfor_cond__await': flow_awaitfor_cond__await, 'flow_awaitfor_cond__then': flow_awaitfor_cond__then, 'flow_awaitfor_cond__awaitfor': flow_awaitfor_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_awaitfor_first_string__await': flow_awaitfor_first_string__await, 'flow_awaitfor_first_string__then': flow_awaitfor_first_string__then, 'flow_awaitfor_first_string__awaitfor': flow_awaitfor_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
