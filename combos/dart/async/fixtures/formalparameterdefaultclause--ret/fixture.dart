import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__await(int x, [int y = -5]) {
  p('fixture.dart:11:5 growflow_default_kept_arg__await');
  return x + y;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__await(a);
  final r2 = growflow_default_kept_arg__await(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__await() async {
  p('fixture.dart:27:14 flow_default_kept_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int growflow_default_kept_arg__then(int x, [int y = -5]) {
  p('fixture.dart:34:5 growflow_default_kept_arg__then');
  return x + y;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:39:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__then(a);
  final r2 = growflow_default_kept_arg__then(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__then() async {
  p('fixture.dart:50:14 flow_default_kept_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int growflow_default_kept_arg__listen(int x, [int y = -5]) {
  p('fixture.dart:58:5 growflow_default_kept_arg__listen');
  return x + y;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__listen(a);
  final r2 = growflow_default_kept_arg__listen(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__listen() async {
  p('fixture.dart:74:14 flow_default_kept_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:79:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int growflow_default_kept_arg__listen_async(int x, [int y = -5]) {
  p('fixture.dart:91:5 growflow_default_kept_arg__listen_async');
  return x + y;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:96:13 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__listen_async(a);
  final r2 = growflow_default_kept_arg__listen_async(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> flow_default_kept_arg__listen_async() async {
  p('fixture.dart:107:14 flow_default_kept_arg__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:112:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int growflow_default_kept_arg__awaitfor(int x, [int y = -5]) {
  p('fixture.dart:124:5 growflow_default_kept_arg__awaitfor');
  return x + y;
}

Future<void> flow_default_kept_arg__awaitfor() async {
  p('fixture.dart:129:14 flow_default_kept_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__awaitfor(a);
    final r2 = growflow_default_kept_arg__awaitfor(-5, b);
    final r = r1 + r2;
    ctxGot = r;
  }
  sink(ctxGot);
}

int growctrl_1__await(int x, [int y = -5]) {
  p('fixture.dart:146:5 growctrl_1__await');
  return x + y;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__await(a);
  final r2 = growctrl_1__await(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int growctrl_1__then(int x, [int y = -5]) {
  p('fixture.dart:169:5 growctrl_1__then');
  return x + y;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:174:13 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__then(a);
  final r2 = growctrl_1__then(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int growctrl_1__listen(int x, [int y = -5]) {
  p('fixture.dart:193:5 growctrl_1__listen');
  return x + y;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:198:13 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__listen(a);
  final r2 = growctrl_1__listen(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:209:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:214:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int growctrl_1__listen_async(int x, [int y = -5]) {
  p('fixture.dart:226:5 growctrl_1__listen_async');
  return x + y;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:231:13 ctxListenAC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__listen_async(a);
  final r2 = growctrl_1__listen_async(-5, b);
  final r = r1 + r2;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:242:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:247:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int growctrl_1__awaitfor(int x, [int y = -5]) {
  p('fixture.dart:259:5 growctrl_1__awaitfor');
  return x + y;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:264:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__awaitfor(a);
    final r2 = growctrl_1__awaitfor(-5, b);
    final r = r1 + r2;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__await': flow_default_kept_arg__await, 'flow_default_kept_arg__then': flow_default_kept_arg__then, 'flow_default_kept_arg__listen': flow_default_kept_arg__listen, 'flow_default_kept_arg__listen_async': flow_default_kept_arg__listen_async, 'flow_default_kept_arg__awaitfor': flow_default_kept_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
