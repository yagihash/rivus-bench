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

int idfnflow_fn_arg_result__awaitfor(int a) {
  p('fixture.dart:79:5 idfnflow_fn_arg_result__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result__awaitfor() async {
  p('fixture.dart:84:14 flow_fn_arg_result__awaitfor');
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
  p('fixture.dart:96:5 idfnctrl_1__await');
  return a;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int idfnctrl_1__then(int a) {
  p('fixture.dart:115:5 idfnctrl_1__then');
  return a;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:128:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int idfnctrl_1__listen(int a) {
  p('fixture.dart:135:5 idfnctrl_1__listen');
  return a;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:140:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:148:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:153:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int idfnctrl_1__awaitfor(int a) {
  p('fixture.dart:164:5 idfnctrl_1__awaitfor');
  return a;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:169:14 ctrl_1__awaitfor');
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
  p('fixture.dart:181:8 idfnflow_fn_arg_result_string__await');
  return a;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:186:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__await(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__await() async {
  p('fixture.dart:194:14 flow_fn_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String idfnflow_fn_arg_result_string__then(String a) {
  p('fixture.dart:200:8 idfnflow_fn_arg_result_string__then');
  return a;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__then(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__then() async {
  p('fixture.dart:213:14 flow_fn_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String idfnflow_fn_arg_result_string__listen(String a) {
  p('fixture.dart:220:8 idfnflow_fn_arg_result_string__listen');
  return a;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__listen(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__listen() async {
  p('fixture.dart:233:14 flow_fn_arg_result_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:238:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String idfnflow_fn_arg_result_string__awaitfor(String a) {
  p('fixture.dart:249:8 idfnflow_fn_arg_result_string__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result_string__awaitfor() async {
  p('fixture.dart:254:14 flow_fn_arg_result_string__awaitfor');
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
  p('fixture.dart:266:8 idfnctrl_2__await');
  return a;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:271:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:279:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String idfnctrl_2__then(String a) {
  p('fixture.dart:285:8 idfnctrl_2__then');
  return a;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:298:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String idfnctrl_2__listen(String a) {
  p('fixture.dart:305:8 idfnctrl_2__listen');
  return a;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__listen(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:318:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:323:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String idfnctrl_2__awaitfor(String a) {
  p('fixture.dart:334:8 idfnctrl_2__awaitfor');
  return a;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:339:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final r = idfnctrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__await': flow_fn_arg_result__await, 'flow_fn_arg_result__then': flow_fn_arg_result__then, 'flow_fn_arg_result__listen': flow_fn_arg_result__listen, 'flow_fn_arg_result__awaitfor': flow_fn_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_fn_arg_result_string__await': flow_fn_arg_result_string__await, 'flow_fn_arg_result_string__then': flow_fn_arg_result_string__then, 'flow_fn_arg_result_string__listen': flow_fn_arg_result_string__listen, 'flow_fn_arg_result_string__awaitfor': flow_fn_arg_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
