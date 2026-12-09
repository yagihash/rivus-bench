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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__await() async {
  p('fixture.dart:27:14 flow_method_arg_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Mtflow_method_arg_result__then {
  int pass(int v) {
    p('fixture.dart:34:7 Mtflow_method_arg_result__then.pass');
    return v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__then() async {
  p('fixture.dart:49:14 flow_method_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Mtflow_method_arg_result__listen {
  int pass(int v) {
    p('fixture.dart:57:7 Mtflow_method_arg_result__listen.pass');
    return v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> flow_method_arg_result__listen() async {
  p('fixture.dart:72:14 flow_method_arg_result__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Mtflow_method_arg_result__awaitfor {
  int pass(int v) {
    p('fixture.dart:89:7 Mtflow_method_arg_result__awaitfor.pass');
    return v;
  }
}

Future<void> flow_method_arg_result__awaitfor() async {
  p('fixture.dart:95:14 flow_method_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Mtctrl_1__await {
  int pass(int v) {
    p('fixture.dart:109:7 Mtctrl_1__await.pass');
    return v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__await();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:124:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Mtctrl_1__then {
  int pass(int v) {
    p('fixture.dart:131:7 Mtctrl_1__then.pass');
    return v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__then();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:146:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Mtctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:154:7 Mtctrl_1__listen.pass');
    return v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:160:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__listen();
  final r = o.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:169:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Mtctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:186:7 Mtctrl_1__awaitfor.pass');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:192:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Mtctrl_1__awaitfor();
    final r = o.pass(a);
    sink(r);
  }
}

class Mtflow_method_arg_result_string__await {
  String pass(String v) {
    p('fixture.dart:206:10 Mtflow_method_arg_result_string__await.pass');
    return v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:212:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__await() async {
  p('fixture.dart:221:14 flow_method_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Mtflow_method_arg_result_string__then {
  String pass(String v) {
    p('fixture.dart:228:10 Mtflow_method_arg_result_string__then.pass');
    return v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:234:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__then() async {
  p('fixture.dart:243:14 flow_method_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Mtflow_method_arg_result_string__listen {
  String pass(String v) {
    p('fixture.dart:251:10 Mtflow_method_arg_result_string__listen.pass');
    return v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:257:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> flow_method_arg_result_string__listen() async {
  p('fixture.dart:266:14 flow_method_arg_result_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:271:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Mtflow_method_arg_result_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:283:10 Mtflow_method_arg_result_string__awaitfor.pass');
    return v;
  }
}

Future<void> flow_method_arg_result_string__awaitfor() async {
  p('fixture.dart:289:14 flow_method_arg_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Mtflow_method_arg_result_string__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

class Mtctrl_2__await {
  String pass(String v) {
    p('fixture.dart:303:10 Mtctrl_2__await.pass');
    return v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__await();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:318:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Mtctrl_2__then {
  String pass(String v) {
    p('fixture.dart:325:10 Mtctrl_2__then.pass');
    return v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:331:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__then();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:340:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Mtctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:348:10 Mtctrl_2__listen.pass');
    return v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:354:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__listen();
  final r = o.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:363:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:368:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Mtctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:380:10 Mtctrl_2__awaitfor.pass');
    return v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:386:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Mtctrl_2__awaitfor();
    final r = o.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__await': flow_method_arg_result__await, 'flow_method_arg_result__then': flow_method_arg_result__then, 'flow_method_arg_result__listen': flow_method_arg_result__listen, 'flow_method_arg_result__awaitfor': flow_method_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_method_arg_result_string__await': flow_method_arg_result_string__await, 'flow_method_arg_result_string__then': flow_method_arg_result_string__then, 'flow_method_arg_result_string__listen': flow_method_arg_result_string__listen, 'flow_method_arg_result_string__awaitfor': flow_method_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
