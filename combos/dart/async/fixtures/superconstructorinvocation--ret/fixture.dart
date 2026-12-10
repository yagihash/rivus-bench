import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Sbflow_super_call_arg_field__await {
  final int a;

  Sbflow_super_call_arg_field__await(this.a) {
    p('fixture.dart:14:3 Sbflow_super_call_arg_field__await');
  }
}

class Sdflow_super_call_arg_field__await extends Sbflow_super_call_arg_field__await {
  Sdflow_super_call_arg_field__await(int v)
      : super(v);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:24:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__await(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__await() async {
  p('fixture.dart:32:14 flow_super_call_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__then {
  final int a;

  Sbflow_super_call_arg_field__then(this.a) {
    p('fixture.dart:42:3 Sbflow_super_call_arg_field__then');
  }
}

class Sdflow_super_call_arg_field__then extends Sbflow_super_call_arg_field__then {
  Sdflow_super_call_arg_field__then(int v)
      : super(v);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__then(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__then() async {
  p('fixture.dart:60:14 flow_super_call_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Sbflow_super_call_arg_field__listen {
  final int a;

  Sbflow_super_call_arg_field__listen(this.a) {
    p('fixture.dart:71:3 Sbflow_super_call_arg_field__listen');
  }
}

class Sdflow_super_call_arg_field__listen extends Sbflow_super_call_arg_field__listen {
  Sdflow_super_call_arg_field__listen(int v)
      : super(v);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:81:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__listen(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__listen() async {
  p('fixture.dart:89:14 flow_super_call_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:94:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Sbflow_super_call_arg_field__listen_async {
  final int a;

  Sbflow_super_call_arg_field__listen_async(this.a) {
    p('fixture.dart:109:3 Sbflow_super_call_arg_field__listen_async');
  }
}

class Sdflow_super_call_arg_field__listen_async extends Sbflow_super_call_arg_field__listen_async {
  Sdflow_super_call_arg_field__listen_async(int v)
      : super(v);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:119:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Sdflow_super_call_arg_field__listen_async(a).a;
  return r;
}

Future<void> flow_super_call_arg_field__listen_async() async {
  p('fixture.dart:127:14 flow_super_call_arg_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:132:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Sbflow_super_call_arg_field__awaitfor {
  final int a;

  Sbflow_super_call_arg_field__awaitfor(this.a) {
    p('fixture.dart:147:3 Sbflow_super_call_arg_field__awaitfor');
  }
}

class Sdflow_super_call_arg_field__awaitfor extends Sbflow_super_call_arg_field__awaitfor {
  Sdflow_super_call_arg_field__awaitfor(int v)
      : super(v);
}

Future<void> flow_super_call_arg_field__awaitfor() async {
  p('fixture.dart:157:14 flow_super_call_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Sdflow_super_call_arg_field__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Sbctrl_1__await {
  final int a;

  Sbctrl_1__await(this.a) {
    p('fixture.dart:174:3 Sbctrl_1__await');
  }
}

class Sdctrl_1__await extends Sbctrl_1__await {
  Sdctrl_1__await(int v)
      : super(v);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__await(a).a;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:192:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Sbctrl_1__then {
  final int a;

  Sbctrl_1__then(this.a) {
    p('fixture.dart:202:3 Sbctrl_1__then');
  }
}

class Sdctrl_1__then extends Sbctrl_1__then {
  Sdctrl_1__then(int v)
      : super(v);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:212:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__then(a).a;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:220:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Sbctrl_1__listen {
  final int a;

  Sbctrl_1__listen(this.a) {
    p('fixture.dart:231:3 Sbctrl_1__listen');
  }
}

class Sdctrl_1__listen extends Sbctrl_1__listen {
  Sdctrl_1__listen(int v)
      : super(v);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:241:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__listen(a).a;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:249:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:254:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Sbctrl_1__listen_async {
  final int a;

  Sbctrl_1__listen_async(this.a) {
    p('fixture.dart:269:3 Sbctrl_1__listen_async');
  }
}

class Sdctrl_1__listen_async extends Sbctrl_1__listen_async {
  Sdctrl_1__listen_async(int v)
      : super(v);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:279:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Sdctrl_1__listen_async(a).a;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:287:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:292:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Sbctrl_1__awaitfor {
  final int a;

  Sbctrl_1__awaitfor(this.a) {
    p('fixture.dart:307:3 Sbctrl_1__awaitfor');
  }
}

class Sdctrl_1__awaitfor extends Sbctrl_1__awaitfor {
  Sdctrl_1__awaitfor(int v)
      : super(v);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:317:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Sdctrl_1__awaitfor(a).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field__await': flow_super_call_arg_field__await, 'flow_super_call_arg_field__then': flow_super_call_arg_field__then, 'flow_super_call_arg_field__listen': flow_super_call_arg_field__listen, 'flow_super_call_arg_field__listen_async': flow_super_call_arg_field__listen_async, 'flow_super_call_arg_field__awaitfor': flow_super_call_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
