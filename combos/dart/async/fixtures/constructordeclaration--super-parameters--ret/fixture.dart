import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Baseflow_super_arg_field__await {
  final int a;
  final int b;
  Baseflow_super_arg_field__await(this.a, this.b);
}

class Derivedflow_super_arg_field__await extends Baseflow_super_arg_field__await {
  Derivedflow_super_arg_field__await(super.a, super.b);
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__await(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__await() async {
  p('fixture.dart:29:14 flow_super_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Baseflow_super_arg_field__then {
  final int a;
  final int b;
  Baseflow_super_arg_field__then(this.a, this.b);
}

class Derivedflow_super_arg_field__then extends Baseflow_super_arg_field__then {
  Derivedflow_super_arg_field__then(super.a, super.b);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__then(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__then() async {
  p('fixture.dart:54:14 flow_super_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Baseflow_super_arg_field__listen {
  final int a;
  final int b;
  Baseflow_super_arg_field__listen(this.a, this.b);
}

class Derivedflow_super_arg_field__listen extends Baseflow_super_arg_field__listen {
  Derivedflow_super_arg_field__listen(super.a, super.b);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:72:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__listen(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__listen() async {
  p('fixture.dart:80:14 flow_super_arg_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Baseflow_super_arg_field__listen_async {
  final int a;
  final int b;
  Baseflow_super_arg_field__listen_async(this.a, this.b);
}

class Derivedflow_super_arg_field__listen_async extends Baseflow_super_arg_field__listen_async {
  Derivedflow_super_arg_field__listen_async(super.a, super.b);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:107:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Derivedflow_super_arg_field__listen_async(a, 0).a;
  return r;
}

Future<void> flow_super_arg_field__listen_async() async {
  p('fixture.dart:115:14 flow_super_arg_field__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Baseflow_super_arg_field__awaitfor {
  final int a;
  final int b;
  Baseflow_super_arg_field__awaitfor(this.a, this.b);
}

class Derivedflow_super_arg_field__awaitfor extends Baseflow_super_arg_field__awaitfor {
  Derivedflow_super_arg_field__awaitfor(super.a, super.b);
}

Future<void> flow_super_arg_field__awaitfor() async {
  p('fixture.dart:142:14 flow_super_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Derivedflow_super_arg_field__awaitfor(a, 0).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Basectrl_1__await {
  final int a;
  final int b;
  Basectrl_1__await(this.a, this.b);
}

class Derivedctrl_1__await extends Basectrl_1__await {
  Derivedctrl_1__await(super.a, super.b);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:166:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__await(a, 0).a;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Basectrl_1__then {
  final int a;
  final int b;
  Basectrl_1__then(this.a, this.b);
}

class Derivedctrl_1__then extends Basectrl_1__then {
  Derivedctrl_1__then(super.a, super.b);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:191:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__then(a, 0).a;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Basectrl_1__listen {
  final int a;
  final int b;
  Basectrl_1__listen(this.a, this.b);
}

class Derivedctrl_1__listen extends Basectrl_1__listen {
  Derivedctrl_1__listen(super.a, super.b);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:217:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__listen(a, 0).a;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Basectrl_1__listen_async {
  final int a;
  final int b;
  Basectrl_1__listen_async(this.a, this.b);
}

class Derivedctrl_1__listen_async extends Basectrl_1__listen_async {
  Derivedctrl_1__listen_async(super.a, super.b);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:252:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Derivedctrl_1__listen_async(a, 0).a;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Basectrl_1__awaitfor {
  final int a;
  final int b;
  Basectrl_1__awaitfor(this.a, this.b);
}

class Derivedctrl_1__awaitfor extends Basectrl_1__awaitfor {
  Derivedctrl_1__awaitfor(super.a, super.b);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:287:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Derivedctrl_1__awaitfor(a, 0).a;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_arg_field__await': flow_super_arg_field__await, 'flow_super_arg_field__then': flow_super_arg_field__then, 'flow_super_arg_field__listen': flow_super_arg_field__listen, 'flow_super_arg_field__listen_async': flow_super_arg_field__listen_async, 'flow_super_arg_field__awaitfor': flow_super_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
