import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field__await {
  final int b;
  Fiflow_init_arg_field__await(int v) : this.b = v;
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:16:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__await(a).b;
  return r;
}

Future<void> flow_init_arg_field__await() async {
  p('fixture.dart:24:14 flow_init_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Fiflow_init_arg_field__then {
  final int b;
  Fiflow_init_arg_field__then(int v) : this.b = v;
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__then(a).b;
  return r;
}

Future<void> flow_init_arg_field__then() async {
  p('fixture.dart:44:14 flow_init_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Fiflow_init_arg_field__listen {
  final int b;
  Fiflow_init_arg_field__listen(int v) : this.b = v;
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:57:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__listen(a).b;
  return r;
}

Future<void> flow_init_arg_field__listen() async {
  p('fixture.dart:65:14 flow_init_arg_field__listen');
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

class Fiflow_init_arg_field__listen_async {
  final int b;
  Fiflow_init_arg_field__listen_async(int v) : this.b = v;
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:87:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__listen_async(a).b;
  return r;
}

Future<void> flow_init_arg_field__listen_async() async {
  p('fixture.dart:95:14 flow_init_arg_field__listen_async');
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

class Fiflow_init_arg_field__awaitfor {
  final int b;
  Fiflow_init_arg_field__awaitfor(int v) : this.b = v;
}

Future<void> flow_init_arg_field__awaitfor() async {
  p('fixture.dart:117:14 flow_init_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Fiflow_init_arg_field__awaitfor(a).b;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Fictrl_1__await {
  final int b;
  Fictrl_1__await(int v) : this.b = v;
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:136:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__await(a).b;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Fictrl_1__then {
  final int b;
  Fictrl_1__then(int v) : this.b = v;
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__then(a).b;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Fictrl_1__listen {
  final int b;
  Fictrl_1__listen(int v) : this.b = v;
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__listen(a).b;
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

class Fictrl_1__listen_async {
  final int b;
  Fictrl_1__listen_async(int v) : this.b = v;
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:207:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__listen_async(a).b;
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

class Fictrl_1__awaitfor {
  final int b;
  Fictrl_1__awaitfor(int v) : this.b = v;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:237:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Fictrl_1__awaitfor(a).b;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field__await': flow_init_arg_field__await, 'flow_init_arg_field__then': flow_init_arg_field__then, 'flow_init_arg_field__listen': flow_init_arg_field__listen, 'flow_init_arg_field__listen_async': flow_init_arg_field__listen_async, 'flow_init_arg_field__awaitfor': flow_init_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
