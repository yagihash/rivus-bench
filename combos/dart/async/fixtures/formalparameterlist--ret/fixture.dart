import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__await(int x, {int q = -5}) {
  p('fixture.dart:11:5 mixflow_list_positional__await');
  return x + q;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__await(a, q: b);
  return r;
}

Future<void> flow_list_positional__await() async {
  p('fixture.dart:25:14 flow_list_positional__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

int mixflow_list_positional__then(int x, {int q = -5}) {
  p('fixture.dart:32:5 mixflow_list_positional__then');
  return x + q;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__then(a, q: b);
  return r;
}

Future<void> flow_list_positional__then() async {
  p('fixture.dart:46:14 flow_list_positional__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

int mixflow_list_positional__listen(int x, {int q = -5}) {
  p('fixture.dart:54:5 mixflow_list_positional__listen');
  return x + q;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__listen(a, q: b);
  return r;
}

Future<void> flow_list_positional__listen() async {
  p('fixture.dart:68:14 flow_list_positional__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int mixflow_list_positional__listen_async(int x, {int q = -5}) {
  p('fixture.dart:85:5 mixflow_list_positional__listen_async');
  return x + q;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:90:13 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__listen_async(a, q: b);
  return r;
}

Future<void> flow_list_positional__listen_async() async {
  p('fixture.dart:99:14 flow_list_positional__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:104:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int mixflow_list_positional__awaitfor(int x, {int q = -5}) {
  p('fixture.dart:116:5 mixflow_list_positional__awaitfor');
  return x + q;
}

Future<void> flow_list_positional__awaitfor() async {
  p('fixture.dart:121:14 flow_list_positional__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__awaitfor(a, q: b);
    ctxGot = r;
  }
  sink(ctxGot);
}

int mixctrl_1__await(int x, {int q = -5}) {
  p('fixture.dart:136:5 mixctrl_1__await');
  return x + q;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:141:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__await(a, q: b);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

int mixctrl_1__then(int x, {int q = -5}) {
  p('fixture.dart:157:5 mixctrl_1__then');
  return x + q;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__then(a, q: b);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

int mixctrl_1__listen(int x, {int q = -5}) {
  p('fixture.dart:179:5 mixctrl_1__listen');
  return x + q;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__listen(a, q: b);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:193:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:198:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int mixctrl_1__listen_async(int x, {int q = -5}) {
  p('fixture.dart:210:5 mixctrl_1__listen_async');
  return x + q;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenAC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__listen_async(a, q: b);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:224:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:229:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

int mixctrl_1__awaitfor(int x, {int q = -5}) {
  p('fixture.dart:241:5 mixctrl_1__awaitfor');
  return x + q;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:246:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__awaitfor(a, q: b);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__await': flow_list_positional__await, 'flow_list_positional__then': flow_list_positional__then, 'flow_list_positional__listen': flow_list_positional__listen, 'flow_list_positional__listen_async': flow_list_positional__listen_async, 'flow_list_positional__awaitfor': flow_list_positional__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
