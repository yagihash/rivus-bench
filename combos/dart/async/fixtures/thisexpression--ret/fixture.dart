import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__await {
  int v = 0;
  Cellflow_this_field_chain__await put(int x) {
    p('fixture.dart:13:36 Cellflow_this_field_chain__await.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__await();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> flow_this_field_chain__await() async {
  p('fixture.dart:30:14 flow_this_field_chain__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Cellflow_this_field_chain__then {
  int v = 0;
  Cellflow_this_field_chain__then put(int x) {
    p('fixture.dart:39:35 Cellflow_this_field_chain__then.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:46:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__then();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> flow_this_field_chain__then() async {
  p('fixture.dart:56:14 flow_this_field_chain__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Cellflow_this_field_chain__listen {
  int v = 0;
  Cellflow_this_field_chain__listen put(int x) {
    p('fixture.dart:66:37 Cellflow_this_field_chain__listen.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:73:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__listen();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> flow_this_field_chain__listen() async {
  p('fixture.dart:83:14 flow_this_field_chain__listen');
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

class Cellflow_this_field_chain__awaitfor {
  int v = 0;
  Cellflow_this_field_chain__awaitfor put(int x) {
    p('fixture.dart:102:39 Cellflow_this_field_chain__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> flow_this_field_chain__awaitfor() async {
  p('fixture.dart:109:14 flow_this_field_chain__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Cellctrl_1__await {
  int v = 0;
  Cellctrl_1__await put(int x) {
    p('fixture.dart:127:21 Cellctrl_1__await.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:134:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__await();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Cellctrl_1__then {
  int v = 0;
  Cellctrl_1__then put(int x) {
    p('fixture.dart:153:20 Cellctrl_1__then.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:160:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__then();
  final d1 = c.put(a);
  final r = d1.v;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Cellctrl_1__listen {
  int v = 0;
  Cellctrl_1__listen put(int x) {
    p('fixture.dart:180:22 Cellctrl_1__listen.put');
    this.v = x;
    return this;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:187:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__listen();
  final d1 = c.put(a);
  final r = d1.v;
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

class Cellctrl_1__awaitfor {
  int v = 0;
  Cellctrl_1__awaitfor put(int x) {
    p('fixture.dart:216:24 Cellctrl_1__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:223:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__await': flow_this_field_chain__await, 'flow_this_field_chain__then': flow_this_field_chain__then, 'flow_this_field_chain__listen': flow_this_field_chain__listen, 'flow_this_field_chain__awaitfor': flow_this_field_chain__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
