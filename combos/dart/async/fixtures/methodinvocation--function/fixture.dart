import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int idfnflow_fn_arg_result__await(int a) {
  p('fixture.dart:11:5 idfnflow_fn_arg_result__await');
  return a;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__await(a);
  sink(r);
}

Future<void> flow_fn_arg_result__await() async {
  p('fixture.dart:24:14 flow_fn_arg_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int idfnflow_fn_arg_result__then(int a) {
  p('fixture.dart:30:5 idfnflow_fn_arg_result__then');
  return a;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__then(a);
  sink(r);
}

Future<void> flow_fn_arg_result__then() async {
  p('fixture.dart:43:14 flow_fn_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int idfnflow_fn_arg_result__listen(int a) {
  p('fixture.dart:50:5 idfnflow_fn_arg_result__listen');
  return a;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__listen(a);
  sink(r);
}

Future<void> flow_fn_arg_result__listen() async {
  p('fixture.dart:63:14 flow_fn_arg_result__listen');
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

int idfnflow_fn_arg_result__listen_async(int a) {
  p('fixture.dart:79:5 idfnflow_fn_arg_result__listen_async');
  return a;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__listen_async(a);
  sink(r);
}

Future<void> flow_fn_arg_result__listen_async() async {
  p('fixture.dart:92:14 flow_fn_arg_result__listen_async');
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

int idfnflow_fn_arg_result__awaitfor(int a) {
  p('fixture.dart:108:5 idfnflow_fn_arg_result__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result__awaitfor() async {
  p('fixture.dart:113:14 flow_fn_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__awaitfor(a);
    sink(r);
  }
}

int idfnctrl_1__await(int a) {
  p('fixture.dart:125:5 idfnctrl_1__await');
  return a;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int idfnctrl_1__then(int a) {
  p('fixture.dart:144:5 idfnctrl_1__then');
  return a;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int idfnctrl_1__listen(int a) {
  p('fixture.dart:164:5 idfnctrl_1__listen');
  return a;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:169:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen(a);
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

int idfnctrl_1__listen_async(int a) {
  p('fixture.dart:193:5 idfnctrl_1__listen_async');
  return a;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:198:14 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen_async(a);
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

int idfnctrl_1__awaitfor(int a) {
  p('fixture.dart:222:5 idfnctrl_1__awaitfor');
  return a;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__awaitfor(a);
    sink(r);
  }
}

String idfnflow_fn_arg_result_string__await(String a) {
  p('fixture.dart:239:8 idfnflow_fn_arg_result_string__await');
  return a;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:244:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__await(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__await() async {
  p('fixture.dart:252:14 flow_fn_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String idfnflow_fn_arg_result_string__then(String a) {
  p('fixture.dart:258:8 idfnflow_fn_arg_result_string__then');
  return a;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__then(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__then() async {
  p('fixture.dart:271:14 flow_fn_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String idfnflow_fn_arg_result_string__listen(String a) {
  p('fixture.dart:278:8 idfnflow_fn_arg_result_string__listen');
  return a;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__listen(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__listen() async {
  p('fixture.dart:291:14 flow_fn_arg_result_string__listen');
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

String idfnflow_fn_arg_result_string__listen_async(String a) {
  p('fixture.dart:307:8 idfnflow_fn_arg_result_string__listen_async');
  return a;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:312:14 ctxListenASE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__listen_async(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__listen_async() async {
  p('fixture.dart:320:14 flow_fn_arg_result_string__listen_async');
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

String idfnflow_fn_arg_result_string__awaitfor(String a) {
  p('fixture.dart:336:8 idfnflow_fn_arg_result_string__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result_string__awaitfor() async {
  p('fixture.dart:341:14 flow_fn_arg_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c20";
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result_string__awaitfor(a);
    sinkString(r);
  }
}

String idfnctrl_2__await(String a) {
  p('fixture.dart:353:8 idfnctrl_2__await');
  return a;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String idfnctrl_2__then(String a) {
  p('fixture.dart:372:8 idfnctrl_2__then');
  return a;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:377:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String idfnctrl_2__listen(String a) {
  p('fixture.dart:392:8 idfnctrl_2__listen');
  return a;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:397:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__listen(a);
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

String idfnctrl_2__listen_async(String a) {
  p('fixture.dart:421:8 idfnctrl_2__listen_async');
  return a;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenASC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__listen_async(a);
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

String idfnctrl_2__awaitfor(String a) {
  p('fixture.dart:450:8 idfnctrl_2__awaitfor');
  return a;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:455:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__await': flow_fn_arg_result__await, 'flow_fn_arg_result__then': flow_fn_arg_result__then, 'flow_fn_arg_result__listen': flow_fn_arg_result__listen, 'flow_fn_arg_result__listen_async': flow_fn_arg_result__listen_async, 'flow_fn_arg_result__awaitfor': flow_fn_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_fn_arg_result_string__await': flow_fn_arg_result_string__await, 'flow_fn_arg_result_string__then': flow_fn_arg_result_string__then, 'flow_fn_arg_result_string__listen': flow_fn_arg_result_string__listen, 'flow_fn_arg_result_string__listen_async': flow_fn_arg_result_string__listen_async, 'flow_fn_arg_result_string__awaitfor': flow_fn_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
