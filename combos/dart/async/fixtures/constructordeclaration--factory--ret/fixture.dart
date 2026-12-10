import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__await {
  final int n;
  Shapeflow_factory_arg_field__await._(this.n);

  factory Shapeflow_factory_arg_field__await(int n) {
    p('fixture.dart:15:11 Shapeflow_factory_arg_field__await');
    return Shapeflow_factory_arg_field__await._(n);
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__await(a).n;
  return r;
}

Future<void> flow_factory_arg_field__await() async {
  p('fixture.dart:29:14 flow_factory_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__then {
  final int n;
  Shapeflow_factory_arg_field__then._(this.n);

  factory Shapeflow_factory_arg_field__then(int n) {
    p('fixture.dart:40:11 Shapeflow_factory_arg_field__then');
    return Shapeflow_factory_arg_field__then._(n);
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__then(a).n;
  return r;
}

Future<void> flow_factory_arg_field__then() async {
  p('fixture.dart:54:14 flow_factory_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Shapeflow_factory_arg_field__listen {
  final int n;
  Shapeflow_factory_arg_field__listen._(this.n);

  factory Shapeflow_factory_arg_field__listen(int n) {
    p('fixture.dart:66:11 Shapeflow_factory_arg_field__listen');
    return Shapeflow_factory_arg_field__listen._(n);
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__listen(a).n;
  return r;
}

Future<void> flow_factory_arg_field__listen() async {
  p('fixture.dart:80:14 flow_factory_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Shapeflow_factory_arg_field__listen_async {
  final int n;
  Shapeflow_factory_arg_field__listen_async._(this.n);

  factory Shapeflow_factory_arg_field__listen_async(int n) {
    p('fixture.dart:101:11 Shapeflow_factory_arg_field__listen_async');
    return Shapeflow_factory_arg_field__listen_async._(n);
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:107:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__listen_async(a).n;
  return r;
}

Future<void> flow_factory_arg_field__listen_async() async {
  p('fixture.dart:115:14 flow_factory_arg_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Shapeflow_factory_arg_field__awaitfor {
  final int n;
  Shapeflow_factory_arg_field__awaitfor._(this.n);

  factory Shapeflow_factory_arg_field__awaitfor(int n) {
    p('fixture.dart:136:11 Shapeflow_factory_arg_field__awaitfor');
    return Shapeflow_factory_arg_field__awaitfor._(n);
  }
}

Future<void> flow_factory_arg_field__awaitfor() async {
  p('fixture.dart:142:14 flow_factory_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__awaitfor(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Shapectrl_1__await {
  final int n;
  Shapectrl_1__await._(this.n);

  factory Shapectrl_1__await(int n) {
    p('fixture.dart:160:11 Shapectrl_1__await');
    return Shapectrl_1__await._(n);
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:166:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__await(a).n;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Shapectrl_1__then {
  final int n;
  Shapectrl_1__then._(this.n);

  factory Shapectrl_1__then(int n) {
    p('fixture.dart:185:11 Shapectrl_1__then');
    return Shapectrl_1__then._(n);
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:191:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__then(a).n;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Shapectrl_1__listen {
  final int n;
  Shapectrl_1__listen._(this.n);

  factory Shapectrl_1__listen(int n) {
    p('fixture.dart:211:11 Shapectrl_1__listen');
    return Shapectrl_1__listen._(n);
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:217:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__listen(a).n;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Shapectrl_1__listen_async {
  final int n;
  Shapectrl_1__listen_async._(this.n);

  factory Shapectrl_1__listen_async(int n) {
    p('fixture.dart:246:11 Shapectrl_1__listen_async');
    return Shapectrl_1__listen_async._(n);
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:252:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__listen_async(a).n;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Shapectrl_1__awaitfor {
  final int n;
  Shapectrl_1__awaitfor._(this.n);

  factory Shapectrl_1__awaitfor(int n) {
    p('fixture.dart:281:11 Shapectrl_1__awaitfor');
    return Shapectrl_1__awaitfor._(n);
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:287:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__awaitfor(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__await': flow_factory_arg_field__await, 'flow_factory_arg_field__then': flow_factory_arg_field__then, 'flow_factory_arg_field__listen': flow_factory_arg_field__listen, 'flow_factory_arg_field__listen_async': flow_factory_arg_field__listen_async, 'flow_factory_arg_field__awaitfor': flow_factory_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
