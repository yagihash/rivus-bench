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

Stream<int> genflow_awaitfor_first__listen_async(int a, int b) async* {
  p('fixture.dart:109:13 genflow_awaitfor_first__listen_async');
  yield a;
  yield b;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:115:13 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_first__listen_async(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_first__listen_async() async {
  p('fixture.dart:131:14 flow_awaitfor_first__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:136:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_first__awaitfor(int a, int b) async* {
  p('fixture.dart:148:13 genflow_awaitfor_first__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_first__awaitfor() async {
  p('fixture.dart:154:14 flow_awaitfor_first__awaitfor');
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
  p('fixture.dart:176:13 genflow_awaitfor_cond__await');
  yield a;
  yield b;
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:182:13 ctxAwaitI');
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
  p('fixture.dart:198:14 flow_awaitfor_cond__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__then(int a, int b) async* {
  p('fixture.dart:205:13 genflow_awaitfor_cond__then');
  yield a;
  yield b;
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:211:13 ctxThenI');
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
  p('fixture.dart:227:14 flow_awaitfor_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Stream<int> genflow_awaitfor_cond__listen(int a, int b) async* {
  p('fixture.dart:235:13 genflow_awaitfor_cond__listen');
  yield a;
  yield b;
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:241:13 ctxListenI');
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
  p('fixture.dart:257:14 flow_awaitfor_cond__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_cond__listen_async(int a, int b) async* {
  p('fixture.dart:274:13 genflow_awaitfor_cond__listen_async');
  yield a;
  yield b;
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:280:13 ctxListenAI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  var x = 0;
  await for (final e in genflow_awaitfor_cond__listen_async(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> flow_awaitfor_cond__listen_async() async {
  p('fixture.dart:296:14 flow_awaitfor_cond__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genflow_awaitfor_cond__awaitfor(int a, int b) async* {
  p('fixture.dart:313:13 genflow_awaitfor_cond__awaitfor');
  yield a;
  yield b;
}

Future<void> flow_awaitfor_cond__awaitfor() async {
  p('fixture.dart:319:14 flow_awaitfor_cond__awaitfor');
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
  p('fixture.dart:341:13 genctrl_1__await');
  yield a;
  yield b;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:347:13 ctxAwaitC');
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
  p('fixture.dart:363:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Stream<int> genctrl_1__then(int a, int b) async* {
  p('fixture.dart:370:13 genctrl_1__then');
  yield a;
  yield b;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:376:13 ctxThenC');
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
  p('fixture.dart:392:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Stream<int> genctrl_1__listen(int a, int b) async* {
  p('fixture.dart:400:13 genctrl_1__listen');
  yield a;
  yield b;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:406:13 ctxListenC');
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
  p('fixture.dart:422:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:427:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genctrl_1__listen_async(int a, int b) async* {
  p('fixture.dart:439:13 genctrl_1__listen_async');
  yield a;
  yield b;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:445:13 ctxListenAC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  var x = 0;
  await for (final e in genctrl_1__listen_async(a, b)) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  return x;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:461:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:466:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Stream<int> genctrl_1__awaitfor(int a, int b) async* {
  p('fixture.dart:478:13 genctrl_1__awaitfor');
  yield a;
  yield b;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:484:14 ctrl_1__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_awaitfor_first__await': flow_awaitfor_first__await, 'flow_awaitfor_first__then': flow_awaitfor_first__then, 'flow_awaitfor_first__listen': flow_awaitfor_first__listen, 'flow_awaitfor_first__listen_async': flow_awaitfor_first__listen_async, 'flow_awaitfor_first__awaitfor': flow_awaitfor_first__awaitfor, 'flow_awaitfor_cond__await': flow_awaitfor_cond__await, 'flow_awaitfor_cond__then': flow_awaitfor_cond__then, 'flow_awaitfor_cond__listen': flow_awaitfor_cond__listen, 'flow_awaitfor_cond__listen_async': flow_awaitfor_cond__listen_async, 'flow_awaitfor_cond__awaitfor': flow_awaitfor_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
