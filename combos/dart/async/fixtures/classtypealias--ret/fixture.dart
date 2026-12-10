import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_alias_mixin_super_arg__await.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__await on Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:18:7 Mxflow_alias_mixin_super_arg__await.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__await = Bsflow_alias_mixin_super_arg__await with Mxflow_alias_mixin_super_arg__await;

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__await();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__await() async {
  p('fixture.dart:34:14 flow_alias_mixin_super_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:42:7 Bsflow_alias_mixin_super_arg__then.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__then on Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:48:7 Mxflow_alias_mixin_super_arg__then.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__then = Bsflow_alias_mixin_super_arg__then with Mxflow_alias_mixin_super_arg__then;

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__then();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__then() async {
  p('fixture.dart:64:14 flow_alias_mixin_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:73:7 Bsflow_alias_mixin_super_arg__listen.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__listen on Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:79:7 Mxflow_alias_mixin_super_arg__listen.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__listen = Bsflow_alias_mixin_super_arg__listen with Mxflow_alias_mixin_super_arg__listen;

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:86:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__listen();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__listen() async {
  p('fixture.dart:95:14 flow_alias_mixin_super_arg__listen');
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

class Bsflow_alias_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:113:7 Bsflow_alias_mixin_super_arg__listen_async.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__listen_async on Bsflow_alias_mixin_super_arg__listen_async {
  int pass(int v) {
    p('fixture.dart:119:7 Mxflow_alias_mixin_super_arg__listen_async.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__listen_async = Bsflow_alias_mixin_super_arg__listen_async with Mxflow_alias_mixin_super_arg__listen_async;

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:126:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__listen_async();
  final r = h.pass(a);
  return r;
}

Future<void> flow_alias_mixin_super_arg__listen_async() async {
  p('fixture.dart:135:14 flow_alias_mixin_super_arg__listen_async');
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

class Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:153:7 Bsflow_alias_mixin_super_arg__awaitfor.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__awaitfor on Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:159:7 Mxflow_alias_mixin_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__awaitfor = Bsflow_alias_mixin_super_arg__awaitfor with Mxflow_alias_mixin_super_arg__awaitfor;

Future<void> flow_alias_mixin_super_arg__awaitfor() async {
  p('fixture.dart:166:14 flow_alias_mixin_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:182:7 Bsctrl_1__await.pass');
    return v;
  }
}
mixin Mxctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:188:7 Mxctrl_1__await.pass');
    return super.pass(v);
  }
}
class ABctrl_1__await = Bsctrl_1__await with Mxctrl_1__await;

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:195:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__await();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:204:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:212:7 Bsctrl_1__then.pass');
    return v;
  }
}
mixin Mxctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:218:7 Mxctrl_1__then.pass');
    return super.pass(v);
  }
}
class ABctrl_1__then = Bsctrl_1__then with Mxctrl_1__then;

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:225:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__then();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:234:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:243:7 Bsctrl_1__listen.pass');
    return v;
  }
}
mixin Mxctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:249:7 Mxctrl_1__listen.pass');
    return super.pass(v);
  }
}
class ABctrl_1__listen = Bsctrl_1__listen with Mxctrl_1__listen;

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:256:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__listen();
  final r = h.pass(a);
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

class Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:283:7 Bsctrl_1__listen_async.pass');
    return v;
  }
}
mixin Mxctrl_1__listen_async on Bsctrl_1__listen_async {
  int pass(int v) {
    p('fixture.dart:289:7 Mxctrl_1__listen_async.pass');
    return super.pass(v);
  }
}
class ABctrl_1__listen_async = Bsctrl_1__listen_async with Mxctrl_1__listen_async;

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:296:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__listen_async();
  final r = h.pass(a);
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

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:323:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}
mixin Mxctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:329:7 Mxctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}
class ABctrl_1__awaitfor = Bsctrl_1__awaitfor with Mxctrl_1__awaitfor;

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:336:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__await': flow_alias_mixin_super_arg__await, 'flow_alias_mixin_super_arg__then': flow_alias_mixin_super_arg__then, 'flow_alias_mixin_super_arg__listen': flow_alias_mixin_super_arg__listen, 'flow_alias_mixin_super_arg__listen_async': flow_alias_mixin_super_arg__listen_async, 'flow_alias_mixin_super_arg__awaitfor': flow_alias_mixin_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
