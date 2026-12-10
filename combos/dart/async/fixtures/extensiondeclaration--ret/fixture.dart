import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__await {
  int v = 0;
}

extension BxExtflow_extension_method_arg__await on Bxflow_extension_method_arg__await {
  int add(int by) {
    p('fixture.dart:16:7 BxExtflow_extension_method_arg__await.add');
    return v + by;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__await();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__await() async {
  p('fixture.dart:31:14 flow_extension_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bxflow_extension_method_arg__then {
  int v = 0;
}

extension BxExtflow_extension_method_arg__then on Bxflow_extension_method_arg__then {
  int add(int by) {
    p('fixture.dart:43:7 BxExtflow_extension_method_arg__then.add');
    return v + by;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:49:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__then();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__then() async {
  p('fixture.dart:58:14 flow_extension_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bxflow_extension_method_arg__listen {
  int v = 0;
}

extension BxExtflow_extension_method_arg__listen on Bxflow_extension_method_arg__listen {
  int add(int by) {
    p('fixture.dart:71:7 BxExtflow_extension_method_arg__listen.add');
    return v + by;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:77:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__listen();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__listen() async {
  p('fixture.dart:86:14 flow_extension_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:91:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bxflow_extension_method_arg__listen_async {
  int v = 0;
}

extension BxExtflow_extension_method_arg__listen_async on Bxflow_extension_method_arg__listen_async {
  int add(int by) {
    p('fixture.dart:108:7 BxExtflow_extension_method_arg__listen_async.add');
    return v + by;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:114:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__listen_async();
  final r = b.add(a);
  return r;
}

Future<void> flow_extension_method_arg__listen_async() async {
  p('fixture.dart:123:14 flow_extension_method_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:128:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bxflow_extension_method_arg__awaitfor {
  int v = 0;
}

extension BxExtflow_extension_method_arg__awaitfor on Bxflow_extension_method_arg__awaitfor {
  int add(int by) {
    p('fixture.dart:145:7 BxExtflow_extension_method_arg__awaitfor.add');
    return v + by;
  }
}

Future<void> flow_extension_method_arg__awaitfor() async {
  p('fixture.dart:151:14 flow_extension_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__awaitfor();
    final r = b.add(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bxctrl_1__await {
  int v = 0;
}

extension BxExtctrl_1__await on Bxctrl_1__await {
  int add(int by) {
    p('fixture.dart:171:7 BxExtctrl_1__await.add');
    return v + by;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__await();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__then {
  int v = 0;
}

extension BxExtctrl_1__then on Bxctrl_1__then {
  int add(int by) {
    p('fixture.dart:198:7 BxExtctrl_1__then.add');
    return v + by;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:204:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__then();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bxctrl_1__listen {
  int v = 0;
}

extension BxExtctrl_1__listen on Bxctrl_1__listen {
  int add(int by) {
    p('fixture.dart:226:7 BxExtctrl_1__listen.add');
    return v + by;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:232:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__listen();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:241:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bxctrl_1__listen_async {
  int v = 0;
}

extension BxExtctrl_1__listen_async on Bxctrl_1__listen_async {
  int add(int by) {
    p('fixture.dart:263:7 BxExtctrl_1__listen_async.add');
    return v + by;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:269:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__listen_async();
  final r = b.add(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:278:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bxctrl_1__awaitfor {
  int v = 0;
}

extension BxExtctrl_1__awaitfor on Bxctrl_1__awaitfor {
  int add(int by) {
    p('fixture.dart:300:7 BxExtctrl_1__awaitfor.add');
    return v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:306:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__awaitfor();
    final r = b.add(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__await': flow_extension_method_arg__await, 'flow_extension_method_arg__then': flow_extension_method_arg__then, 'flow_extension_method_arg__listen': flow_extension_method_arg__listen, 'flow_extension_method_arg__listen_async': flow_extension_method_arg__listen_async, 'flow_extension_method_arg__awaitfor': flow_extension_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
