import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Opflow_operator_receiver_field__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:13:16 Opflow_operator_receiver_field__await.+');
    return n + o;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__await();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> flow_operator_receiver_field__await() async {
  p('fixture.dart:30:14 flow_operator_receiver_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Opflow_operator_receiver_field__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:39:16 Opflow_operator_receiver_field__then.+');
    return n + o;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__then();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> flow_operator_receiver_field__then() async {
  p('fixture.dart:56:14 flow_operator_receiver_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Opflow_operator_receiver_field__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:66:16 Opflow_operator_receiver_field__listen.+');
    return n + o;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__listen();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> flow_operator_receiver_field__listen() async {
  p('fixture.dart:83:14 flow_operator_receiver_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Opflow_operator_receiver_field__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:102:16 Opflow_operator_receiver_field__awaitfor.+');
    return n + o;
  }
}

Future<void> flow_operator_receiver_field__awaitfor() async {
  p('fixture.dart:108:14 flow_operator_receiver_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final o = Opflow_operator_receiver_field__awaitfor();
    o.n = a;
    final r = o + b;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Opctrl_1__await {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:127:16 Opctrl_1__await.+');
    return n + o;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:133:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__await();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Opctrl_1__then {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:153:16 Opctrl_1__then.+');
    return n + o;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:159:13 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__then();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Opctrl_1__listen {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:180:16 Opctrl_1__listen.+');
    return n + o;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:186:13 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__listen();
  o.n = a;
  final r = o + b;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:197:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Opctrl_1__awaitfor {
  int n = 0;
  int operator +(int o) {
    p('fixture.dart:216:16 Opctrl_1__awaitfor.+');
    return n + o;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:222:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final o = Opctrl_1__awaitfor();
    o.n = a;
    final r = o + b;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_receiver_field__await': flow_operator_receiver_field__await, 'flow_operator_receiver_field__then': flow_operator_receiver_field__then, 'flow_operator_receiver_field__listen': flow_operator_receiver_field__listen, 'flow_operator_receiver_field__awaitfor': flow_operator_receiver_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
