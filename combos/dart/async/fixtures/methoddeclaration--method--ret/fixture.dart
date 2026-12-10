import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__await {
  int pass(int v) {
    p('fixture.dart:12:7 Mtflow_method_arg_result__await.pass');
    return v;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__await();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__await() async {
  p('fixture.dart:27:14 flow_method_arg_result__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Mtflow_method_arg_result__then {
  int pass(int v) {
    p('fixture.dart:35:7 Mtflow_method_arg_result__then.pass');
    return v;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:41:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__then();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__then() async {
  p('fixture.dart:50:14 flow_method_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Mtflow_method_arg_result__listen {
  int pass(int v) {
    p('fixture.dart:59:7 Mtflow_method_arg_result__listen.pass');
    return v;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:65:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__listen();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__listen() async {
  p('fixture.dart:74:14 flow_method_arg_result__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:79:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Mtflow_method_arg_result__listen_async {
  int pass(int v) {
    p('fixture.dart:92:7 Mtflow_method_arg_result__listen_async.pass');
    return v;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:98:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__listen_async();
  final r = o.pass(a);
  return r;
}

Future<void> flow_method_arg_result__listen_async() async {
  p('fixture.dart:107:14 flow_method_arg_result__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:112:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Mtflow_method_arg_result__awaitfor {
  int pass(int v) {
    p('fixture.dart:125:7 Mtflow_method_arg_result__awaitfor.pass');
    return v;
  }
}

Future<void> flow_method_arg_result__awaitfor() async {
  p('fixture.dart:131:14 flow_method_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__awaitfor();
    final r = o.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Mtctrl_1__await {
  int pass(int v) {
    p('fixture.dart:147:7 Mtctrl_1__await.pass');
    return v;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:153:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__await();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Mtctrl_1__then {
  int pass(int v) {
    p('fixture.dart:170:7 Mtctrl_1__then.pass');
    return v;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:176:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__then();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Mtctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:194:7 Mtctrl_1__listen.pass');
    return v;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:200:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__listen();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Mtctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:227:7 Mtctrl_1__listen_async.pass');
    return v;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:233:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__listen_async();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Mtctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:260:7 Mtctrl_1__awaitfor.pass');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:266:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__awaitfor();
    final r = o.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__await': flow_method_arg_result__await, 'flow_method_arg_result__then': flow_method_arg_result__then, 'flow_method_arg_result__listen': flow_method_arg_result__listen, 'flow_method_arg_result__listen_async': flow_method_arg_result__listen_async, 'flow_method_arg_result__awaitfor': flow_method_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
