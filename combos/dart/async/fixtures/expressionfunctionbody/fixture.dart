import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int giveflow_arrow_body_result__await(int v) => v; // @p 48-49 fixture.dart:11:5 giveflow_arrow_body_result__await

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:13:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__await(a);
  sink(r);
}

Future<void> flow_arrow_body_result__await() async {
  p('fixture.dart:21:14 flow_arrow_body_result__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int giveflow_arrow_body_result__then(int v) => v; // @p 47-48 fixture.dart:27:5 giveflow_arrow_body_result__then

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__then(a);
  sink(r);
}

Future<void> flow_arrow_body_result__then() async {
  p('fixture.dart:37:14 flow_arrow_body_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int giveflow_arrow_body_result__listen(int v) => v; // @p 49-50 fixture.dart:44:5 giveflow_arrow_body_result__listen

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__listen(a);
  sink(r);
}

Future<void> flow_arrow_body_result__listen() async {
  p('fixture.dart:54:14 flow_arrow_body_result__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:59:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int giveflow_arrow_body_result__awaitfor(int v) => v; // @p 51-52 fixture.dart:70:5 giveflow_arrow_body_result__awaitfor

Future<void> flow_arrow_body_result__awaitfor() async {
  p('fixture.dart:72:14 flow_arrow_body_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = giveflow_arrow_body_result__awaitfor(a);
    sink(r);
  }
}

int givectrl_1__await(int v) => v; // @p 32-33 fixture.dart:84:5 givectrl_1__await

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:86:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:94:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int givectrl_1__then(int v) => v; // @p 31-32 fixture.dart:100:5 givectrl_1__then

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:102:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:110:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int givectrl_1__listen(int v) => v; // @p 33-34 fixture.dart:117:5 givectrl_1__listen

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__listen(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:127:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:132:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int givectrl_1__awaitfor(int v) => v; // @p 35-36 fixture.dart:143:5 givectrl_1__awaitfor

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:145:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = givectrl_1__awaitfor(a);
    sink(r);
  }
}

String giveflow_arrow_body_result_string__await(String v) => v; // @p 61-62 fixture.dart:157:8 giveflow_arrow_body_result_string__await

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:159:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__await(a);
  sinkString(r);
}

Future<void> flow_arrow_body_result_string__await() async {
  p('fixture.dart:167:14 flow_arrow_body_result_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String giveflow_arrow_body_result_string__then(String v) => v; // @p 60-61 fixture.dart:173:8 giveflow_arrow_body_result_string__then

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:175:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__then(a);
  sinkString(r);
}

Future<void> flow_arrow_body_result_string__then() async {
  p('fixture.dart:183:14 flow_arrow_body_result_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String giveflow_arrow_body_result_string__listen(String v) => v; // @p 62-63 fixture.dart:190:8 giveflow_arrow_body_result_string__listen

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:192:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__listen(a);
  sinkString(r);
}

Future<void> flow_arrow_body_result_string__listen() async {
  p('fixture.dart:200:14 flow_arrow_body_result_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:205:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String giveflow_arrow_body_result_string__awaitfor(String v) => v; // @p 64-65 fixture.dart:216:8 giveflow_arrow_body_result_string__awaitfor

Future<void> flow_arrow_body_result_string__awaitfor() async {
  p('fixture.dart:218:14 flow_arrow_body_result_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = giveflow_arrow_body_result_string__awaitfor(a);
    sinkString(r);
  }
}

String givectrl_2__await(String v) => v; // @p 38-39 fixture.dart:230:8 givectrl_2__await

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:232:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:240:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String givectrl_2__then(String v) => v; // @p 37-38 fixture.dart:246:8 givectrl_2__then

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:248:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:256:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String givectrl_2__listen(String v) => v; // @p 39-40 fixture.dart:263:8 givectrl_2__listen

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:265:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__listen(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:273:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:278:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String givectrl_2__awaitfor(String v) => v; // @p 41-42 fixture.dart:289:8 givectrl_2__awaitfor

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:291:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = givectrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_arrow_body_result__await': flow_arrow_body_result__await, 'flow_arrow_body_result__then': flow_arrow_body_result__then, 'flow_arrow_body_result__listen': flow_arrow_body_result__listen, 'flow_arrow_body_result__awaitfor': flow_arrow_body_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_arrow_body_result_string__await': flow_arrow_body_result_string__await, 'flow_arrow_body_result_string__then': flow_arrow_body_result_string__then, 'flow_arrow_body_result_string__listen': flow_arrow_body_result_string__listen, 'flow_arrow_body_result_string__awaitfor': flow_arrow_body_result_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
