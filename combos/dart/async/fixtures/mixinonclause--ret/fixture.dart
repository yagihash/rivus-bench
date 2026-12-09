import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_mixin_on_super_arg__await.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__await on Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:19:7 Moflow_mixin_on_super_arg__await.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__await extends Bsflow_mixin_on_super_arg__await with Moflow_mixin_on_super_arg__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:27:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__await();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_on_super_arg__await() async {
  p('fixture.dart:36:14 flow_mixin_on_super_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:44:7 Bsflow_mixin_on_super_arg__then.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__then on Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:51:7 Moflow_mixin_on_super_arg__then.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__then extends Bsflow_mixin_on_super_arg__then with Moflow_mixin_on_super_arg__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__then();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_on_super_arg__then() async {
  p('fixture.dart:68:14 flow_mixin_on_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:77:7 Bsflow_mixin_on_super_arg__listen.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__listen on Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:84:7 Moflow_mixin_on_super_arg__listen.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__listen extends Bsflow_mixin_on_super_arg__listen with Moflow_mixin_on_super_arg__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:92:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__listen();
  final r = h.pass(a);
  return r;
}

Future<void> flow_mixin_on_super_arg__listen() async {
  p('fixture.dart:101:14 flow_mixin_on_super_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:106:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:119:7 Bsflow_mixin_on_super_arg__awaitfor.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__awaitfor on Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:126:7 Moflow_mixin_on_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__awaitfor extends Bsflow_mixin_on_super_arg__awaitfor with Moflow_mixin_on_super_arg__awaitfor {}

Future<void> flow_mixin_on_super_arg__awaitfor() async {
  p('fixture.dart:134:14 flow_mixin_on_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:150:7 Bsctrl_1__await.pass');
    return v;
  }
}

mixin Moctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:157:7 Moctrl_1__await.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__await extends Bsctrl_1__await with Moctrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:165:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__await();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:182:7 Bsctrl_1__then.pass');
    return v;
  }
}

mixin Moctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:189:7 Moctrl_1__then.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__then extends Bsctrl_1__then with Moctrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:197:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__then();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:206:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:215:7 Bsctrl_1__listen.pass');
    return v;
  }
}

mixin Moctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:222:7 Moctrl_1__listen.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__listen extends Bsctrl_1__listen with Moctrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:230:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__listen();
  final r = h.pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:239:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:244:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:257:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}

mixin Moctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:264:7 Moctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__awaitfor extends Bsctrl_1__awaitfor with Moctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:272:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__awaitfor();
    final r = h.pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__await': flow_mixin_on_super_arg__await, 'flow_mixin_on_super_arg__then': flow_mixin_on_super_arg__then, 'flow_mixin_on_super_arg__listen': flow_mixin_on_super_arg__listen, 'flow_mixin_on_super_arg__awaitfor': flow_mixin_on_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
