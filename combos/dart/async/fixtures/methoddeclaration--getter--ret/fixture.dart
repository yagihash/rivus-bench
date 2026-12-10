import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gtflow_getter_field_result__await {
  int s = 0;
  int get g {
    p('fixture.dart:13:11 Gtflow_getter_field_result__await.g');
    return s;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__await();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__await() async {
  p('fixture.dart:29:14 flow_getter_field_result__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Gtflow_getter_field_result__then {
  int s = 0;
  int get g {
    p('fixture.dart:38:11 Gtflow_getter_field_result__then.g');
    return s;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__then();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__then() async {
  p('fixture.dart:54:14 flow_getter_field_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Gtflow_getter_field_result__listen {
  int s = 0;
  int get g {
    p('fixture.dart:64:11 Gtflow_getter_field_result__listen.g');
    return s;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__listen();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__listen() async {
  p('fixture.dart:80:14 flow_getter_field_result__listen');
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

class Gtflow_getter_field_result__listen_async {
  int s = 0;
  int get g {
    p('fixture.dart:99:11 Gtflow_getter_field_result__listen_async.g');
    return s;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:105:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__listen_async();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> flow_getter_field_result__listen_async() async {
  p('fixture.dart:115:14 flow_getter_field_result__listen_async');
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

class Gtflow_getter_field_result__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:134:11 Gtflow_getter_field_result__awaitfor.g');
    return s;
  }
}

Future<void> flow_getter_field_result__awaitfor() async {
  p('fixture.dart:140:14 flow_getter_field_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Gtflow_getter_field_result__awaitfor();
    o.s = a;
    final r = o.g;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Gtctrl_1__await {
  int s = 0;
  int get g {
    p('fixture.dart:158:11 Gtctrl_1__await.g');
    return s;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:164:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__await();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Gtctrl_1__then {
  int s = 0;
  int get g {
    p('fixture.dart:183:11 Gtctrl_1__then.g');
    return s;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:189:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__then();
  o.s = a;
  final r = o.g;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Gtctrl_1__listen {
  int s = 0;
  int get g {
    p('fixture.dart:209:11 Gtctrl_1__listen.g');
    return s;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__listen();
  o.s = a;
  final r = o.g;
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

class Gtctrl_1__listen_async {
  int s = 0;
  int get g {
    p('fixture.dart:244:11 Gtctrl_1__listen_async.g');
    return s;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:250:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__listen_async();
  o.s = a;
  final r = o.g;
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

class Gtctrl_1__awaitfor {
  int s = 0;
  int get g {
    p('fixture.dart:279:11 Gtctrl_1__awaitfor.g');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:285:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Gtctrl_1__awaitfor();
    o.s = a;
    final r = o.g;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field_result__await': flow_getter_field_result__await, 'flow_getter_field_result__then': flow_getter_field_result__then, 'flow_getter_field_result__listen': flow_getter_field_result__listen, 'flow_getter_field_result__listen_async': flow_getter_field_result__listen_async, 'flow_getter_field_result__awaitfor': flow_getter_field_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
