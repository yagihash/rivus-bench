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

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__await(a);
  return r;
}

Future<void> flow_fn_arg_result__await() async {
  p('fixture.dart:24:14 flow_fn_arg_result__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int idfnflow_fn_arg_result__then(int a) {
  p('fixture.dart:31:5 idfnflow_fn_arg_result__then');
  return a;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxThenE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__then(a);
  return r;
}

Future<void> flow_fn_arg_result__then() async {
  p('fixture.dart:44:14 flow_fn_arg_result__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int idfnflow_fn_arg_result__listen(int a) {
  p('fixture.dart:52:5 idfnflow_fn_arg_result__listen');
  return a;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxListenE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__listen(a);
  return r;
}

Future<void> flow_fn_arg_result__listen() async {
  p('fixture.dart:65:14 flow_fn_arg_result__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:70:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int idfnflow_fn_arg_result__listen_async(int a) {
  p('fixture.dart:82:5 idfnflow_fn_arg_result__listen_async');
  return a;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:87:13 ctxListenAE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__listen_async(a);
  return r;
}

Future<void> flow_fn_arg_result__listen_async() async {
  p('fixture.dart:95:14 flow_fn_arg_result__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int idfnflow_fn_arg_result__awaitfor(int a) {
  p('fixture.dart:112:5 idfnflow_fn_arg_result__awaitfor');
  return a;
}

Future<void> flow_fn_arg_result__awaitfor() async {
  p('fixture.dart:117:14 flow_fn_arg_result__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 20;
    final a = ctxSrc;
    final r = idfnflow_fn_arg_result__awaitfor(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

int idfnctrl_1__await(int a) {
  p('fixture.dart:131:5 idfnctrl_1__await');
  return a;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__await(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int idfnctrl_1__then(int a) {
  p('fixture.dart:151:5 idfnctrl_1__then');
  return a;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__then(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int idfnctrl_1__listen(int a) {
  p('fixture.dart:172:5 idfnctrl_1__listen');
  return a;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:190:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int idfnctrl_1__listen_async(int a) {
  p('fixture.dart:202:5 idfnctrl_1__listen_async');
  return a;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxListenAC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__listen_async(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:215:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int idfnctrl_1__awaitfor(int a) {
  p('fixture.dart:232:5 idfnctrl_1__awaitfor');
  return a;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:237:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final r = idfnctrl_1__awaitfor(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_result__await': flow_fn_arg_result__await, 'flow_fn_arg_result__then': flow_fn_arg_result__then, 'flow_fn_arg_result__listen': flow_fn_arg_result__listen, 'flow_fn_arg_result__listen_async': flow_fn_arg_result__listen_async, 'flow_fn_arg_result__awaitfor': flow_fn_arg_result__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
