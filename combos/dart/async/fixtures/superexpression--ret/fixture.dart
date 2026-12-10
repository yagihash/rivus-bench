import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_super_method_arg__await {
  int pass(int x) {
    p('fixture.dart:12:7 Upflow_super_method_arg__await.pass');
    return x;
  }
}
class Downflow_super_method_arg__await extends Upflow_super_method_arg__await {
  @override
  int pass(int x) {
    p('fixture.dart:19:7 Downflow_super_method_arg__await.pass');
    return super.pass(x);
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__await();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__await() async {
  p('fixture.dart:34:14 flow_super_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Upflow_super_method_arg__then {
  int pass(int x) {
    p('fixture.dart:42:7 Upflow_super_method_arg__then.pass');
    return x;
  }
}
class Downflow_super_method_arg__then extends Upflow_super_method_arg__then {
  @override
  int pass(int x) {
    p('fixture.dart:49:7 Downflow_super_method_arg__then.pass');
    return super.pass(x);
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__then();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__then() async {
  p('fixture.dart:64:14 flow_super_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Upflow_super_method_arg__listen {
  int pass(int x) {
    p('fixture.dart:73:7 Upflow_super_method_arg__listen.pass');
    return x;
  }
}
class Downflow_super_method_arg__listen extends Upflow_super_method_arg__listen {
  @override
  int pass(int x) {
    p('fixture.dart:80:7 Downflow_super_method_arg__listen.pass');
    return super.pass(x);
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:86:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__listen();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__listen() async {
  p('fixture.dart:95:14 flow_super_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upflow_super_method_arg__listen_async {
  int pass(int x) {
    p('fixture.dart:113:7 Upflow_super_method_arg__listen_async.pass');
    return x;
  }
}
class Downflow_super_method_arg__listen_async extends Upflow_super_method_arg__listen_async {
  @override
  int pass(int x) {
    p('fixture.dart:120:7 Downflow_super_method_arg__listen_async.pass');
    return super.pass(x);
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:126:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__listen_async();
  final r = o.pass(a);
  return r;
}

Future<void> flow_super_method_arg__listen_async() async {
  p('fixture.dart:135:14 flow_super_method_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:140:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upflow_super_method_arg__awaitfor {
  int pass(int x) {
    p('fixture.dart:153:7 Upflow_super_method_arg__awaitfor.pass');
    return x;
  }
}
class Downflow_super_method_arg__awaitfor extends Upflow_super_method_arg__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:160:7 Downflow_super_method_arg__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> flow_super_method_arg__awaitfor() async {
  p('fixture.dart:166:14 flow_super_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_super_method_arg__awaitfor();
    final r = o.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Upctrl_1__await {
  int pass(int x) {
    p('fixture.dart:182:7 Upctrl_1__await.pass');
    return x;
  }
}
class Downctrl_1__await extends Upctrl_1__await {
  @override
  int pass(int x) {
    p('fixture.dart:189:7 Downctrl_1__await.pass');
    return super.pass(x);
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:204:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Upctrl_1__then {
  int pass(int x) {
    p('fixture.dart:212:7 Upctrl_1__then.pass');
    return x;
  }
}
class Downctrl_1__then extends Upctrl_1__then {
  @override
  int pass(int x) {
    p('fixture.dart:219:7 Downctrl_1__then.pass');
    return super.pass(x);
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:225:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:234:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Upctrl_1__listen {
  int pass(int x) {
    p('fixture.dart:243:7 Upctrl_1__listen.pass');
    return x;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {
  @override
  int pass(int x) {
    p('fixture.dart:250:7 Downctrl_1__listen.pass');
    return super.pass(x);
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:256:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:265:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:270:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upctrl_1__listen_async {
  int pass(int x) {
    p('fixture.dart:283:7 Upctrl_1__listen_async.pass');
    return x;
  }
}
class Downctrl_1__listen_async extends Upctrl_1__listen_async {
  @override
  int pass(int x) {
    p('fixture.dart:290:7 Downctrl_1__listen_async.pass');
    return super.pass(x);
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:296:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen_async();
  final r = o.pass(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:305:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:310:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upctrl_1__awaitfor {
  int pass(int x) {
    p('fixture.dart:323:7 Upctrl_1__awaitfor.pass');
    return x;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {
  @override
  int pass(int x) {
    p('fixture.dart:330:7 Downctrl_1__awaitfor.pass');
    return super.pass(x);
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:336:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__awaitfor();
    final r = o.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_method_arg__await': flow_super_method_arg__await, 'flow_super_method_arg__then': flow_super_method_arg__then, 'flow_super_method_arg__listen': flow_super_method_arg__listen, 'flow_super_method_arg__listen_async': flow_super_method_arg__listen_async, 'flow_super_method_arg__awaitfor': flow_super_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
