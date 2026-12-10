import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__await {
  int pass(int x) {
    p('fixture.dart:12:7 Passflow_mixin_method_arg__await.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__await with Passflow_mixin_method_arg__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__await();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__await() async {
  p('fixture.dart:28:14 flow_mixin_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__then {
  int pass(int x) {
    p('fixture.dart:36:7 Passflow_mixin_method_arg__then.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__then with Passflow_mixin_method_arg__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__then();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__then() async {
  p('fixture.dart:52:14 flow_mixin_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__listen {
  int pass(int x) {
    p('fixture.dart:61:7 Passflow_mixin_method_arg__listen.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__listen with Passflow_mixin_method_arg__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__listen();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__listen() async {
  p('fixture.dart:77:14 flow_mixin_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:82:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Passflow_mixin_method_arg__listen_async {
  int pass(int x) {
    p('fixture.dart:95:7 Passflow_mixin_method_arg__listen_async.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__listen_async with Passflow_mixin_method_arg__listen_async {}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:102:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_method_arg__listen_async() async {
  p('fixture.dart:111:14 flow_mixin_method_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:116:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Passflow_mixin_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:129:7 Passflow_mixin_method_arg__awaitfor.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__awaitfor with Passflow_mixin_method_arg__awaitfor {}

Future<void> flow_mixin_method_arg__awaitfor() async {
  p('fixture.dart:136:14 flow_mixin_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

mixin Passctrl_1__await {
  int pass(int x) {
    p('fixture.dart:152:7 Passctrl_1__await.pass');
    return x;
  }
}
class Hostctrl_1__await with Passctrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:159:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__await();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:168:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

mixin Passctrl_1__then {
  int pass(int x) {
    p('fixture.dart:176:7 Passctrl_1__then.pass');
    return x;
  }
}
class Hostctrl_1__then with Passctrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:183:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__then();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:192:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

mixin Passctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:201:7 Passctrl_1__listen.pass');
    return x;
  }
}
class Hostctrl_1__listen with Passctrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:208:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__listen();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:217:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Passctrl_1__listen_async {
  int pass(int x) {
    p('fixture.dart:235:7 Passctrl_1__listen_async.pass');
    return x;
  }
}
class Hostctrl_1__listen_async with Passctrl_1__listen_async {}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:242:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:251:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

mixin Passctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:269:7 Passctrl_1__awaitfor.pass');
    return x;
  }
}
class Hostctrl_1__awaitfor with Passctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:276:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__await': flow_mixin_method_arg__await, 'flow_mixin_method_arg__then': flow_mixin_method_arg__then, 'flow_mixin_method_arg__listen': flow_mixin_method_arg__listen, 'flow_mixin_method_arg__listen_async': flow_mixin_method_arg__listen_async, 'flow_mixin_method_arg__awaitfor': flow_mixin_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
