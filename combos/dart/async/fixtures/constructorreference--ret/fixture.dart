import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field__await {
  final int n;
  Bxflow_tearoff_arg_field__await.named(this.n);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__await.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__await() async {
  p('fixture.dart:25:14 flow_tearoff_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__then {
  final int n;
  Bxflow_tearoff_arg_field__then.named(this.n);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__then.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__then() async {
  p('fixture.dart:46:14 flow_tearoff_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Bxflow_tearoff_arg_field__listen {
  final int n;
  Bxflow_tearoff_arg_field__listen.named(this.n);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:59:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__listen.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__listen() async {
  p('fixture.dart:68:14 flow_tearoff_arg_field__listen');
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

class Bxflow_tearoff_arg_field__listen_async {
  final int n;
  Bxflow_tearoff_arg_field__listen_async.named(this.n);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:90:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__listen_async.named;
  final r = f(a).n;
  return r;
}

Future<void> flow_tearoff_arg_field__listen_async() async {
  p('fixture.dart:99:14 flow_tearoff_arg_field__listen_async');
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

class Bxflow_tearoff_arg_field__awaitfor {
  final int n;
  Bxflow_tearoff_arg_field__awaitfor.named(this.n);
}

Future<void> flow_tearoff_arg_field__awaitfor() async {
  p('fixture.dart:121:14 flow_tearoff_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final f = Bxflow_tearoff_arg_field__awaitfor.named;
    final r = f(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Bxctrl_1__await {
  final int n;
  Bxctrl_1__await.named(this.n);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:141:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__await.named;
  final r = f(a).n;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Bxctrl_1__then {
  final int n;
  Bxctrl_1__then.named(this.n);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:162:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__then.named;
  final r = f(a).n;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Bxctrl_1__listen {
  final int n;
  Bxctrl_1__listen.named(this.n);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__listen.named;
  final r = f(a).n;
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

class Bxctrl_1__listen_async {
  final int n;
  Bxctrl_1__listen_async.named(this.n);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__listen_async.named;
  final r = f(a).n;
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

class Bxctrl_1__awaitfor {
  final int n;
  Bxctrl_1__awaitfor.named(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:246:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final f = Bxctrl_1__awaitfor.named;
    final r = f(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field__await': flow_tearoff_arg_field__await, 'flow_tearoff_arg_field__then': flow_tearoff_arg_field__then, 'flow_tearoff_arg_field__listen': flow_tearoff_arg_field__listen, 'flow_tearoff_arg_field__listen_async': flow_tearoff_arg_field__listen_async, 'flow_tearoff_arg_field__awaitfor': flow_tearoff_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
