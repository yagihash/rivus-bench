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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

int twiceflow_regular_arg_param__awaitfor(x) {
  p('fixture.dart:74:5 twiceflow_regular_arg_param__awaitfor');
  return x + x;
}

Future<void> flow_regular_arg_param__awaitfor() async {
  p('fixture.dart:79:14 flow_regular_arg_param__awaitfor');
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
  p('fixture.dart:91:5 twicectrl_1__await');
  return x + x;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:96:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:104:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int twicectrl_1__then(x) {
  p('fixture.dart:110:5 twicectrl_1__then');
  return x + x;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:123:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int twicectrl_1__listen(x) {
  p('fixture.dart:130:5 twicectrl_1__listen');
  return x + x;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:135:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__listen(a);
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

int twicectrl_1__awaitfor(x) {
  p('fixture.dart:154:5 twicectrl_1__awaitfor');
  return x + x;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:159:14 ctrl_1__awaitfor');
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
  p('fixture.dart:171:8 twiceflow_regular_arg_param_string__await');
  return x + x;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:176:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__await(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__await() async {
  p('fixture.dart:184:14 flow_regular_arg_param_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String twiceflow_regular_arg_param_string__then(x) {
  p('fixture.dart:190:8 twiceflow_regular_arg_param_string__then');
  return x + x;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:195:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__then(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__then() async {
  p('fixture.dart:203:14 flow_regular_arg_param_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String twiceflow_regular_arg_param_string__listen(x) {
  p('fixture.dart:210:8 twiceflow_regular_arg_param_string__listen');
  return x + x;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:215:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__listen(a);
  sinkString(r);
}

Future<void> flow_regular_arg_param_string__listen() async {
  p('fixture.dart:223:14 flow_regular_arg_param_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

String twiceflow_regular_arg_param_string__awaitfor(x) {
  p('fixture.dart:234:8 twiceflow_regular_arg_param_string__awaitfor');
  return x + x;
}

Future<void> flow_regular_arg_param_string__awaitfor() async {
  p('fixture.dart:239:14 flow_regular_arg_param_string__awaitfor');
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
  p('fixture.dart:251:8 twicectrl_2__await');
  return x + x;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:256:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:264:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String twicectrl_2__then(x) {
  p('fixture.dart:270:8 twicectrl_2__then');
  return x + x;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:275:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:283:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String twicectrl_2__listen(x) {
  p('fixture.dart:290:8 twicectrl_2__listen');
  return x + x;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:295:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__listen(a);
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

String twicectrl_2__awaitfor(x) {
  p('fixture.dart:314:8 twicectrl_2__awaitfor');
  return x + x;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:319:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = twicectrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_regular_arg_param__await': flow_regular_arg_param__await, 'flow_regular_arg_param__then': flow_regular_arg_param__then, 'flow_regular_arg_param__listen': flow_regular_arg_param__listen, 'flow_regular_arg_param__awaitfor': flow_regular_arg_param__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_regular_arg_param_string__await': flow_regular_arg_param_string__await, 'flow_regular_arg_param_string__then': flow_regular_arg_param_string__then, 'flow_regular_arg_param_string__listen': flow_regular_arg_param_string__listen, 'flow_regular_arg_param_string__awaitfor': flow_regular_arg_param_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
