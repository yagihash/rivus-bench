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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:17:13 ctxAwaitE');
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
  return x;
}

Future<void> flow_awaitfor_first__await() async {
  p('fixture.dart:33:14 flow_awaitfor_first__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__then(int a, int b) async* {
  p('fixture.dart:40:13 genflow_awaitfor_first__then');
  yield a;
  yield b;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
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
  return x;
}

Future<void> flow_awaitfor_first__then() async {
  p('fixture.dart:62:14 flow_awaitfor_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_first__listen(int a, int b) async* {
  p('fixture.dart:70:13 genflow_awaitfor_first__listen');
  yield a;
  yield b;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:76:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_first__listen() async {
  p('fixture.dart:92:14 flow_awaitfor_first__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_first__awaitfor(int a, int b) async* {
  p('fixture.dart:109:13 genflow_awaitfor_first__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__awaitfor() async {
  p('fixture.dart:115:14 flow_awaitfor_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_cond__await(int a, int b) async* {
  p('fixture.dart:137:13 genflow_awaitfor_cond__await');
  yield a;
  yield b;
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:143:13 ctxAwaitI');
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
  return x;
}

Future<void> flow_awaitfor_cond__await() async {
  p('fixture.dart:159:14 flow_awaitfor_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__then(int a, int b) async* {
  p('fixture.dart:166:13 genflow_awaitfor_cond__then');
  yield a;
  yield b;
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:172:13 ctxThenI');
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
  return x;
}

Future<void> flow_awaitfor_cond__then() async {
  p('fixture.dart:188:14 flow_awaitfor_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__listen(int a, int b) async* {
  p('fixture.dart:196:13 genflow_awaitfor_cond__listen');
  yield a;
  yield b;
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:202:13 ctxListenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_cond__listen() async {
  p('fixture.dart:218:14 flow_awaitfor_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:223:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_cond__awaitfor(int a, int b) async* {
  p('fixture.dart:235:13 genflow_awaitfor_cond__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__awaitfor() async {
  p('fixture.dart:241:14 flow_awaitfor_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

Stream<int> genctrl_1__await(int a, int b) async* {
  p('fixture.dart:263:13 genctrl_1__await');
  yield a;
  yield b;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:269:13 ctxAwaitC');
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
  return x;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:285:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__then(int a, int b) async* {
  p('fixture.dart:292:13 genctrl_1__then');
  yield a;
  yield b;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:298:13 ctxThenC');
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
  return x;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:314:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Stream<int> genctrl_1__listen(int a, int b) async* {
  p('fixture.dart:322:13 genctrl_1__listen');
  yield a;
  yield b;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:328:13 ctxListenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__listen(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:344:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:349:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genctrl_1__awaitfor(int a, int b) async* {
  p('fixture.dart:361:13 genctrl_1__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:367:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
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
    ctxGot = x;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__await': flow_awaitfor_first__await, 'flow_awaitfor_first__then': flow_awaitfor_first__then, 'flow_awaitfor_first__listen': flow_awaitfor_first__listen, 'flow_awaitfor_first__awaitfor': flow_awaitfor_first__awaitfor, 'flow_awaitfor_cond__await': flow_awaitfor_cond__await, 'flow_awaitfor_cond__then': flow_awaitfor_cond__then, 'flow_awaitfor_cond__listen': flow_awaitfor_cond__listen, 'flow_awaitfor_cond__awaitfor': flow_awaitfor_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
