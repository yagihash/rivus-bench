import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Spflow_superformal_arg_field__await {
  final int a;

  Spflow_superformal_arg_field__await(this.a) {
    p('fixture.dart:14:3 Spflow_superformal_arg_field__await');
  }
}

class Sqflow_superformal_arg_field__await extends Spflow_superformal_arg_field__await {
  Sqflow_superformal_arg_field__await(super.a);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:23:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__await(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__await() async {
  p('fixture.dart:31:14 flow_superformal_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Spflow_superformal_arg_field__then {
  final int a;

  Spflow_superformal_arg_field__then(this.a) {
    p('fixture.dart:41:3 Spflow_superformal_arg_field__then');
  }
}

class Sqflow_superformal_arg_field__then extends Spflow_superformal_arg_field__then {
  Sqflow_superformal_arg_field__then(super.a);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:50:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__then(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__then() async {
  p('fixture.dart:58:14 flow_superformal_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Spflow_superformal_arg_field__listen {
  final int a;

  Spflow_superformal_arg_field__listen(this.a) {
    p('fixture.dart:69:3 Spflow_superformal_arg_field__listen');
  }
}

class Sqflow_superformal_arg_field__listen extends Spflow_superformal_arg_field__listen {
  Sqflow_superformal_arg_field__listen(super.a);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:78:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__listen(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__listen() async {
  p('fixture.dart:86:14 flow_superformal_arg_field__listen');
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

class Spflow_superformal_arg_field__listen_async {
  final int a;

  Spflow_superformal_arg_field__listen_async(this.a) {
    p('fixture.dart:106:3 Spflow_superformal_arg_field__listen_async');
  }
}

class Sqflow_superformal_arg_field__listen_async extends Spflow_superformal_arg_field__listen_async {
  Sqflow_superformal_arg_field__listen_async(super.a);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:115:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Sqflow_superformal_arg_field__listen_async(a).a;
  return r;
}

Future<void> flow_superformal_arg_field__listen_async() async {
  p('fixture.dart:123:14 flow_superformal_arg_field__listen_async');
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

class Spflow_superformal_arg_field__awaitfor {
  final int a;

  Spflow_superformal_arg_field__awaitfor(this.a) {
    p('fixture.dart:143:3 Spflow_superformal_arg_field__awaitfor');
  }
}

class Sqflow_superformal_arg_field__awaitfor extends Spflow_superformal_arg_field__awaitfor {
  Sqflow_superformal_arg_field__awaitfor(super.a);
}

Future<void> flow_superformal_arg_field__awaitfor() async {
  p('fixture.dart:152:14 flow_superformal_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Sqflow_superformal_arg_field__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Spctrl_1__await {
  final int a;

  Spctrl_1__await(this.a) {
    p('fixture.dart:169:3 Spctrl_1__await');
  }
}

class Sqctrl_1__await extends Spctrl_1__await {
  Sqctrl_1__await(super.a);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:178:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__await(a).a;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Spctrl_1__then {
  final int a;

  Spctrl_1__then(this.a) {
    p('fixture.dart:196:3 Spctrl_1__then');
  }
}

class Sqctrl_1__then extends Spctrl_1__then {
  Sqctrl_1__then(super.a);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:205:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__then(a).a;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Spctrl_1__listen {
  final int a;

  Spctrl_1__listen(this.a) {
    p('fixture.dart:224:3 Spctrl_1__listen');
  }
}

class Sqctrl_1__listen extends Spctrl_1__listen {
  Sqctrl_1__listen(super.a);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:233:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__listen(a).a;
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

class Spctrl_1__listen_async {
  final int a;

  Spctrl_1__listen_async(this.a) {
    p('fixture.dart:261:3 Spctrl_1__listen_async');
  }
}

class Sqctrl_1__listen_async extends Spctrl_1__listen_async {
  Sqctrl_1__listen_async(super.a);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:270:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Sqctrl_1__listen_async(a).a;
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

class Spctrl_1__awaitfor {
  final int a;

  Spctrl_1__awaitfor(this.a) {
    p('fixture.dart:298:3 Spctrl_1__awaitfor');
  }
}

class Sqctrl_1__awaitfor extends Spctrl_1__awaitfor {
  Sqctrl_1__awaitfor(super.a);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:307:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Sqctrl_1__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field__await': flow_superformal_arg_field__await, 'flow_superformal_arg_field__then': flow_superformal_arg_field__then, 'flow_superformal_arg_field__listen': flow_superformal_arg_field__listen, 'flow_superformal_arg_field__listen_async': flow_superformal_arg_field__listen_async, 'flow_superformal_arg_field__awaitfor': flow_superformal_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
