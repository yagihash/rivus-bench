import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__await {
  final int n;
  Tagflow_to_string__await(this.n);
  @override
  String toString() {
    p('fixture.dart:15:10 Tagflow_to_string__await.toString');
    return 'tag$n';
  }
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:21:13 ctxAwaitI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__await() async {
  p('fixture.dart:32:14 flow_to_string__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Tagflow_to_string__then {
  final int n;
  Tagflow_to_string__then(this.n);
  @override
  String toString() {
    p('fixture.dart:43:10 Tagflow_to_string__then.toString');
    return 'tag$n';
  }
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:49:13 ctxThenI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__then() async {
  p('fixture.dart:60:14 flow_to_string__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Tagflow_to_string__listen {
  final int n;
  Tagflow_to_string__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:72:10 Tagflow_to_string__listen.toString');
    return 'tag$n';
  }
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:78:13 ctxListenI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__listen() async {
  p('fixture.dart:89:14 flow_to_string__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:94:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Tagflow_to_string__listen_async {
  final int n;
  Tagflow_to_string__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:110:10 Tagflow_to_string__listen_async.toString');
    return 'tag$n';
  }
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:116:13 ctxListenAI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> flow_to_string__listen_async() async {
  p('fixture.dart:127:14 flow_to_string__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:132:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Tagflow_to_string__awaitfor {
  final int n;
  Tagflow_to_string__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:148:10 Tagflow_to_string__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> flow_to_string__awaitfor() async {
  p('fixture.dart:154:14 flow_to_string__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Tagctrl_1__await {
  final int n;
  Tagctrl_1__await(this.n);
  @override
  String toString() {
    p('fixture.dart:175:10 Tagctrl_1__await.toString');
    return 'tag$n';
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:181:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:192:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Tagctrl_1__then {
  final int n;
  Tagctrl_1__then(this.n);
  @override
  String toString() {
    p('fixture.dart:203:10 Tagctrl_1__then.toString');
    return 'tag$n';
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:209:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:220:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Tagctrl_1__listen {
  final int n;
  Tagctrl_1__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:232:10 Tagctrl_1__listen.toString');
    return 'tag$n';
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:238:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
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

class Tagctrl_1__listen_async {
  final int n;
  Tagctrl_1__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:270:10 Tagctrl_1__listen_async.toString');
    return 'tag$n';
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:276:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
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

class Tagctrl_1__awaitfor {
  final int n;
  Tagctrl_1__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:308:10 Tagctrl_1__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:314:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__await': flow_to_string__await, 'flow_to_string__then': flow_to_string__then, 'flow_to_string__listen': flow_to_string__listen, 'flow_to_string__listen_async': flow_to_string__listen_async, 'flow_to_string__awaitfor': flow_to_string__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
