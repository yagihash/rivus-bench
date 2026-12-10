import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field__await {
  final int n;

  factory Dotflow_redirect_arg_field__await(int n) = Dotflow_redirect_arg_field__await._;

  Dotflow_redirect_arg_field__await._(this.n);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__await(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__await() async {
  p('fixture.dart:27:14 flow_redirect_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__then {
  final int n;

  factory Dotflow_redirect_arg_field__then(int n) = Dotflow_redirect_arg_field__then._;

  Dotflow_redirect_arg_field__then._(this.n);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__then(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__then() async {
  p('fixture.dart:50:14 flow_redirect_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Dotflow_redirect_arg_field__listen {
  final int n;

  factory Dotflow_redirect_arg_field__listen(int n) = Dotflow_redirect_arg_field__listen._;

  Dotflow_redirect_arg_field__listen._(this.n);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__listen(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__listen() async {
  p('fixture.dart:74:14 flow_redirect_arg_field__listen');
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

class Dotflow_redirect_arg_field__listen_async {
  final int n;

  factory Dotflow_redirect_arg_field__listen_async(int n) = Dotflow_redirect_arg_field__listen_async._;

  Dotflow_redirect_arg_field__listen_async._(this.n);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:99:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__listen_async(a).n;
  return r;
}

Future<void> flow_redirect_arg_field__listen_async() async {
  p('fixture.dart:107:14 flow_redirect_arg_field__listen_async');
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

class Dotflow_redirect_arg_field__awaitfor {
  final int n;

  factory Dotflow_redirect_arg_field__awaitfor(int n) = Dotflow_redirect_arg_field__awaitfor._;

  Dotflow_redirect_arg_field__awaitfor._(this.n);
}

Future<void> flow_redirect_arg_field__awaitfor() async {
  p('fixture.dart:132:14 flow_redirect_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Dotflow_redirect_arg_field__awaitfor(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Dotctrl_1__await {
  final int n;

  factory Dotctrl_1__await(int n) = Dotctrl_1__await._;

  Dotctrl_1__await._(this.n);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__await(a).n;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Dotctrl_1__then {
  final int n;

  factory Dotctrl_1__then(int n) = Dotctrl_1__then._;

  Dotctrl_1__then._(this.n);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__then(a).n;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Dotctrl_1__listen {
  final int n;

  factory Dotctrl_1__listen(int n) = Dotctrl_1__listen._;

  Dotctrl_1__listen._(this.n);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:201:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__listen(a).n;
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

class Dotctrl_1__listen_async {
  final int n;

  factory Dotctrl_1__listen_async(int n) = Dotctrl_1__listen_async._;

  Dotctrl_1__listen_async._(this.n);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:234:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__listen_async(a).n;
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

class Dotctrl_1__awaitfor {
  final int n;

  factory Dotctrl_1__awaitfor(int n) = Dotctrl_1__awaitfor._;

  Dotctrl_1__awaitfor._(this.n);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:267:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Dotctrl_1__awaitfor(a).n;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__await': flow_redirect_arg_field__await, 'flow_redirect_arg_field__then': flow_redirect_arg_field__then, 'flow_redirect_arg_field__listen': flow_redirect_arg_field__listen, 'flow_redirect_arg_field__listen_async': flow_redirect_arg_field__listen_async, 'flow_redirect_arg_field__awaitfor': flow_redirect_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
