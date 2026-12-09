import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> giveflow_async_return__await(int v) async {
  p('fixture.dart:11:13 giveflow_async_return__await');
  return v;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__await(a);
  sink(r);
}

Future<void> flow_async_return__await() async {
  p('fixture.dart:24:14 flow_async_return__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<int> giveflow_async_return__then(int v) async {
  p('fixture.dart:30:13 giveflow_async_return__then');
  return v;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__then(a);
  sink(r);
}

Future<void> flow_async_return__then() async {
  p('fixture.dart:43:14 flow_async_return__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<int> giveflow_async_return__listen(int v) async {
  p('fixture.dart:50:13 giveflow_async_return__listen');
  return v;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:55:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__listen(a);
  sink(r);
}

Future<void> flow_async_return__listen() async {
  p('fixture.dart:63:14 flow_async_return__listen');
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

Future<int> giveflow_async_return__awaitfor(int v) async {
  p('fixture.dart:79:13 giveflow_async_return__awaitfor');
  return v;
}

Future<void> flow_async_return__awaitfor() async {
  p('fixture.dart:84:14 flow_async_return__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = await giveflow_async_return__awaitfor(a);
    sink(r);
  }
}

Future<int> givectrl_1__await(int v) async {
  p('fixture.dart:96:13 givectrl_1__await');
  return v;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:101:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__await(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:109:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<int> givectrl_1__then(int v) async {
  p('fixture.dart:115:13 givectrl_1__then');
  return v;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__then(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:128:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<int> givectrl_1__listen(int v) async {
  p('fixture.dart:135:13 givectrl_1__listen');
  return v;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:140:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__listen(a);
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

Future<int> givectrl_1__awaitfor(int v) async {
  p('fixture.dart:164:13 givectrl_1__awaitfor');
  return v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:169:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = await givectrl_1__awaitfor(a);
    sink(r);
  }
}

Future<String> giveflow_async_return_string__await(String v) async {
  p('fixture.dart:181:16 giveflow_async_return_string__await');
  return v;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:186:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__await(a);
  sinkString(r);
}

Future<void> flow_async_return_string__await() async {
  p('fixture.dart:194:14 flow_async_return_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<String> giveflow_async_return_string__then(String v) async {
  p('fixture.dart:200:16 giveflow_async_return_string__then');
  return v;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__then(a);
  sinkString(r);
}

Future<void> flow_async_return_string__then() async {
  p('fixture.dart:213:14 flow_async_return_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<String> giveflow_async_return_string__listen(String v) async {
  p('fixture.dart:220:16 giveflow_async_return_string__listen');
  return v;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:225:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await giveflow_async_return_string__listen(a);
  sinkString(r);
}

Future<void> flow_async_return_string__listen() async {
  p('fixture.dart:233:14 flow_async_return_string__listen');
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

Future<String> giveflow_async_return_string__awaitfor(String v) async {
  p('fixture.dart:249:16 giveflow_async_return_string__awaitfor');
  return v;
}

Future<void> flow_async_return_string__awaitfor() async {
  p('fixture.dart:254:14 flow_async_return_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = await giveflow_async_return_string__awaitfor(a);
    sinkString(r);
  }
}

Future<String> givectrl_2__await(String v) async {
  p('fixture.dart:266:16 givectrl_2__await');
  return v;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:271:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__await(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:279:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<String> givectrl_2__then(String v) async {
  p('fixture.dart:285:16 givectrl_2__then');
  return v;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__then(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:298:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<String> givectrl_2__listen(String v) async {
  p('fixture.dart:305:16 givectrl_2__listen');
  return v;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:310:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await givectrl_2__listen(a);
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

Future<String> givectrl_2__awaitfor(String v) async {
  p('fixture.dart:334:16 givectrl_2__awaitfor');
  return v;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:339:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = await givectrl_2__awaitfor(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_async_return__await': flow_async_return__await, 'flow_async_return__then': flow_async_return__then, 'flow_async_return__listen': flow_async_return__listen, 'flow_async_return__awaitfor': flow_async_return__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_async_return_string__await': flow_async_return_string__await, 'flow_async_return_string__then': flow_async_return_string__then, 'flow_async_return_string__listen': flow_async_return_string__listen, 'flow_async_return_string__awaitfor': flow_async_return_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
