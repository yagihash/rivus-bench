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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int idfnflow_fn_arg_result__awaitfor(int a) {
  p('fixture.dart:74:5 idfnflow_fn_arg_result__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result__awaitfor() async {
  p('fixture.dart:79:14 flow_fn_arg_result__awaitfor');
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
  p('fixture.dart:91:5 idfnctrl_1__await');
  return a;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:96:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:104:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int idfnctrl_1__then(int a) {
  p('fixture.dart:110:5 idfnctrl_1__then');
  return a;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:123:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int idfnctrl_1__listen(int a) {
  p('fixture.dart:130:5 idfnctrl_1__listen');
  return a;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:135:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:143:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int idfnctrl_1__awaitfor(int a) {
  p('fixture.dart:154:5 idfnctrl_1__awaitfor');
  return a;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:159:14 ctrl_1__awaitfor');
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
  p('fixture.dart:171:8 idfnflow_fn_arg_result_string__await');
  return a;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:176:14 ctxAwaitSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__await(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__await() async {
  p('fixture.dart:184:14 flow_fn_arg_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String idfnflow_fn_arg_result_string__then(String a) {
  p('fixture.dart:190:8 idfnflow_fn_arg_result_string__then');
  return a;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:195:14 ctxThenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__then(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__then() async {
  p('fixture.dart:203:14 flow_fn_arg_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String idfnflow_fn_arg_result_string__listen(String a) {
  p('fixture.dart:210:8 idfnflow_fn_arg_result_string__listen');
  return a;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxListenSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__listen(a);
  sinkString(r);
}

Future<void> flow_fn_arg_result_string__listen() async {
  p('fixture.dart:223:14 flow_fn_arg_result_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String idfnflow_fn_arg_result_string__awaitfor(String a) {
  p('fixture.dart:234:8 idfnflow_fn_arg_result_string__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result_string__awaitfor() async {
  p('fixture.dart:239:14 flow_fn_arg_result_string__awaitfor');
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
  p('fixture.dart:251:8 idfnctrl_2__await');
  return a;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:256:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:264:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String idfnctrl_2__then(String a) {
  p('fixture.dart:270:8 idfnctrl_2__then');
  return a;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:275:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:283:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String idfnctrl_2__listen(String a) {
  p('fixture.dart:290:8 idfnctrl_2__listen');
  return a;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:295:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__listen(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:303:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String idfnctrl_2__awaitfor(String a) {
  p('fixture.dart:314:8 idfnctrl_2__awaitfor');
  return a;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:319:14 ctrl_2__awaitfor');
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
