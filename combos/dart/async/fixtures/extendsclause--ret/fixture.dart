import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__await {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Upflow_extends_inherited_field__await.take');
    return s;
  }
}
class Downflow_extends_inherited_field__await extends Upflow_extends_inherited_field__await {}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__await();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_extends_inherited_field__await() async {
  p('fixture.dart:30:14 flow_extends_inherited_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Upflow_extends_inherited_field__then {
  int s = 0;
  int take() {
    p('fixture.dart:39:7 Upflow_extends_inherited_field__then.take');
    return s;
  }
}
class Downflow_extends_inherited_field__then extends Upflow_extends_inherited_field__then {}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__then();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_extends_inherited_field__then() async {
  p('fixture.dart:56:14 flow_extends_inherited_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Upflow_extends_inherited_field__listen {
  int s = 0;
  int take() {
    p('fixture.dart:66:7 Upflow_extends_inherited_field__listen.take');
    return s;
  }
}
class Downflow_extends_inherited_field__listen extends Upflow_extends_inherited_field__listen {}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:73:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__listen();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_extends_inherited_field__listen() async {
  p('fixture.dart:83:14 flow_extends_inherited_field__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upflow_extends_inherited_field__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:102:7 Upflow_extends_inherited_field__awaitfor.take');
    return s;
  }
}
class Downflow_extends_inherited_field__awaitfor extends Upflow_extends_inherited_field__awaitfor {}

Future<void> flow_extends_inherited_field__awaitfor() async {
  p('fixture.dart:109:14 flow_extends_inherited_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__awaitfor();
    o.s = a;
    final r = o.take();
    ctxGot = r;
  }
  sink(ctxGot);
}

class Upctrl_1__await {
  int s = 0;
  int take() {
    p('fixture.dart:127:7 Upctrl_1__await.take');
    return s;
  }
}
class Downctrl_1__await extends Upctrl_1__await {}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:134:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Upctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:153:7 Upctrl_1__then.take');
    return s;
  }
}
class Downctrl_1__then extends Upctrl_1__then {}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:160:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Upctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:180:7 Upctrl_1__listen.take');
    return s;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:187:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:197:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Upctrl_1__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:216:7 Upctrl_1__awaitfor.take');
    return s;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:223:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__awaitfor();
    o.s = a;
    final r = o.take();
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__await': flow_extends_inherited_field__await, 'flow_extends_inherited_field__then': flow_extends_inherited_field__then, 'flow_extends_inherited_field__listen': flow_extends_inherited_field__listen, 'flow_extends_inherited_field__awaitfor': flow_extends_inherited_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
