import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int twiceflow_regular_arg_param__await(x) {
  p('fixture.dart:11:5 twiceflow_regular_arg_param__await');
  return x + x;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__await(a);
  sink(r);
}

Future<void> flow_regular_arg_param__await() async {
  p('fixture.dart:24:14 flow_regular_arg_param__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int twiceflow_regular_arg_param__then(x) {
  p('fixture.dart:30:5 twiceflow_regular_arg_param__then');
  return x + x;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__then(a);
  sink(r);
}

Future<void> flow_regular_arg_param__then() async {
  p('fixture.dart:43:14 flow_regular_arg_param__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int twiceflow_regular_arg_param__listen(x) {
  p('fixture.dart:50:5 twiceflow_regular_arg_param__listen');
  return x + x;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__listen(a);
  sink(r);
}

Future<void> flow_regular_arg_param__listen() async {
  p('fixture.dart:63:14 flow_regular_arg_param__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int twiceflow_regular_arg_param__listen_async(x) {
  p('fixture.dart:79:5 twiceflow_regular_arg_param__listen_async');
  return x + x;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__listen_async(a);
  sink(r);
}

Future<void> flow_regular_arg_param__listen_async() async {
  p('fixture.dart:92:14 flow_regular_arg_param__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int twiceflow_regular_arg_param__awaitfor(x) {
  p('fixture.dart:108:5 twiceflow_regular_arg_param__awaitfor');
  return x + x;
}

Future<void> flow_regular_arg_param__awaitfor() async {
  p('fixture.dart:113:14 flow_regular_arg_param__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = twiceflow_regular_arg_param__awaitfor(a);
    sink(r);
  }
}

int twicectrl_1__await(x) {
  p('fixture.dart:125:5 twicectrl_1__await');
  return x + x;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int twicectrl_1__then(x) {
  p('fixture.dart:144:5 twicectrl_1__then');
  return x + x;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int twicectrl_1__listen(x) {
  p('fixture.dart:164:5 twicectrl_1__listen');
  return x + x;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__listen(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:177:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int twicectrl_1__listen_async(x) {
  p('fixture.dart:193:5 twicectrl_1__listen_async');
  return x + x;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__listen_async(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:206:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int twicectrl_1__awaitfor(x) {
  p('fixture.dart:222:5 twicectrl_1__awaitfor');
  return x + x;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = twicectrl_1__awaitfor(a);
    sink(r);
  }
}

String twiceflow_regular_arg_param_string__await(x) {
  p('fixture.dart:239:8 twiceflow_regular_arg_param_string__await');
  return x + x;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__await(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__await() async {
  p('fixture.dart:252:14 flow_regular_arg_param_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String twiceflow_regular_arg_param_string__then(x) {
  p('fixture.dart:258:8 twiceflow_regular_arg_param_string__then');
  return x + x;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__then(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__then() async {
  p('fixture.dart:271:14 flow_regular_arg_param_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String twiceflow_regular_arg_param_string__listen(x) {
  p('fixture.dart:278:8 twiceflow_regular_arg_param_string__listen');
  return x + x;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__listen(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__listen() async {
  p('fixture.dart:291:14 flow_regular_arg_param_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:296:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String twiceflow_regular_arg_param_string__listen_async(x) {
  p('fixture.dart:307:8 twiceflow_regular_arg_param_string__listen_async');
  return x + x;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__listen_async(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__listen_async() async {
  p('fixture.dart:320:14 flow_regular_arg_param_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:325:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String twiceflow_regular_arg_param_string__awaitfor(x) {
  p('fixture.dart:336:8 twiceflow_regular_arg_param_string__awaitfor');
  return x + x;
}

Future<void> flow_regular_arg_param_string__awaitfor() async {
  p('fixture.dart:341:14 flow_regular_arg_param_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = twiceflow_regular_arg_param_string__awaitfor(a);
    sinkString(r);
  }
}

String twicectrl_2__await(x) {
  p('fixture.dart:353:8 twicectrl_2__await');
  return x + x;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String twicectrl_2__then(x) {
  p('fixture.dart:372:8 twicectrl_2__then');
  return x + x;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String twicectrl_2__listen(x) {
  p('fixture.dart:392:8 twicectrl_2__listen');
  return x + x;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:397:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__listen(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:405:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:410:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String twicectrl_2__listen_async(x) {
  p('fixture.dart:421:8 twicectrl_2__listen_async');
  return x + x;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__listen_async(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:434:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:439:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String twicectrl_2__awaitfor(x) {
  p('fixture.dart:450:8 twicectrl_2__awaitfor');
  return x + x;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:455:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__await': flow_regular_arg_param__await, 'flow_regular_arg_param__then': flow_regular_arg_param__then, 'flow_regular_arg_param__listen': flow_regular_arg_param__listen, 'flow_regular_arg_param__listen_async': flow_regular_arg_param__listen_async, 'flow_regular_arg_param__awaitfor': flow_regular_arg_param__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_regular_arg_param_string__await': flow_regular_arg_param_string__await, 'flow_regular_arg_param_string__then': flow_regular_arg_param_string__then, 'flow_regular_arg_param_string__listen': flow_regular_arg_param_string__listen, 'flow_regular_arg_param_string__listen_async': flow_regular_arg_param_string__listen_async, 'flow_regular_arg_param_string__awaitfor': flow_regular_arg_param_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
