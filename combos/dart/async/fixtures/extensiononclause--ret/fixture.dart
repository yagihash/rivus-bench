import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__await {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__await extends Bqflow_extension_on_sub_method_arg__await {}

extension SqExtflow_extension_on_sub_method_arg__await on Sqflow_extension_on_sub_method_arg__await {
  int addSub(int by) {
    p('fixture.dart:18:7 SqExtflow_extension_on_sub_method_arg__await.addSub');
    return v + by;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__await();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__await() async {
  p('fixture.dart:33:14 flow_extension_on_sub_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__then {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__then extends Bqflow_extension_on_sub_method_arg__then {}

extension SqExtflow_extension_on_sub_method_arg__then on Sqflow_extension_on_sub_method_arg__then {
  int addSub(int by) {
    p('fixture.dart:47:7 SqExtflow_extension_on_sub_method_arg__then.addSub');
    return v + by;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:53:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__then();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__then() async {
  p('fixture.dart:62:14 flow_extension_on_sub_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bqflow_extension_on_sub_method_arg__listen {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__listen extends Bqflow_extension_on_sub_method_arg__listen {}

extension SqExtflow_extension_on_sub_method_arg__listen on Sqflow_extension_on_sub_method_arg__listen {
  int addSub(int by) {
    p('fixture.dart:77:7 SqExtflow_extension_on_sub_method_arg__listen.addSub');
    return v + by;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:83:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__listen();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__listen() async {
  p('fixture.dart:92:14 flow_extension_on_sub_method_arg__listen');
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

class Bqflow_extension_on_sub_method_arg__listen_async {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__listen_async extends Bqflow_extension_on_sub_method_arg__listen_async {}

extension SqExtflow_extension_on_sub_method_arg__listen_async on Sqflow_extension_on_sub_method_arg__listen_async {
  int addSub(int by) {
    p('fixture.dart:116:7 SqExtflow_extension_on_sub_method_arg__listen_async.addSub');
    return v + by;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:122:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__listen_async();
  final r = s.addSub(a);
  return r;
}

Future<void> flow_extension_on_sub_method_arg__listen_async() async {
  p('fixture.dart:131:14 flow_extension_on_sub_method_arg__listen_async');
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

class Bqflow_extension_on_sub_method_arg__awaitfor {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__awaitfor extends Bqflow_extension_on_sub_method_arg__awaitfor {}

extension SqExtflow_extension_on_sub_method_arg__awaitfor on Sqflow_extension_on_sub_method_arg__awaitfor {
  int addSub(int by) {
    p('fixture.dart:155:7 SqExtflow_extension_on_sub_method_arg__awaitfor.addSub');
    return v + by;
  }
}

Future<void> flow_extension_on_sub_method_arg__awaitfor() async {
  p('fixture.dart:161:14 flow_extension_on_sub_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__awaitfor();
    final r = s.addSub(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bqctrl_1__await {
  int v = 0;
}

class Sqctrl_1__await extends Bqctrl_1__await {}

extension SqExtctrl_1__await on Sqctrl_1__await {
  int addSub(int by) {
    p('fixture.dart:183:7 SqExtctrl_1__await.addSub');
    return v + by;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:189:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__await();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bqctrl_1__then {
  int v = 0;
}

class Sqctrl_1__then extends Bqctrl_1__then {}

extension SqExtctrl_1__then on Sqctrl_1__then {
  int addSub(int by) {
    p('fixture.dart:212:7 SqExtctrl_1__then.addSub');
    return v + by;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:218:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__then();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bqctrl_1__listen {
  int v = 0;
}

class Sqctrl_1__listen extends Bqctrl_1__listen {}

extension SqExtctrl_1__listen on Sqctrl_1__listen {
  int addSub(int by) {
    p('fixture.dart:242:7 SqExtctrl_1__listen.addSub');
    return v + by;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:248:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__listen();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bqctrl_1__listen_async {
  int v = 0;
}

class Sqctrl_1__listen_async extends Bqctrl_1__listen_async {}

extension SqExtctrl_1__listen_async on Sqctrl_1__listen_async {
  int addSub(int by) {
    p('fixture.dart:281:7 SqExtctrl_1__listen_async.addSub');
    return v + by;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:287:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__listen_async();
  final r = s.addSub(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bqctrl_1__awaitfor {
  int v = 0;
}

class Sqctrl_1__awaitfor extends Bqctrl_1__awaitfor {}

extension SqExtctrl_1__awaitfor on Sqctrl_1__awaitfor {
  int addSub(int by) {
    p('fixture.dart:320:7 SqExtctrl_1__awaitfor.addSub');
    return v + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:326:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__awaitfor();
    final r = s.addSub(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__await': flow_extension_on_sub_method_arg__await, 'flow_extension_on_sub_method_arg__then': flow_extension_on_sub_method_arg__then, 'flow_extension_on_sub_method_arg__listen': flow_extension_on_sub_method_arg__listen, 'flow_extension_on_sub_method_arg__listen_async': flow_extension_on_sub_method_arg__listen_async, 'flow_extension_on_sub_method_arg__awaitfor': flow_extension_on_sub_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
