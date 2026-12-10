import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__await.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:14:3 Rnflow_named_primary_field__await.make');
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__await.make(a).x;
  return r;
}

Future<void> flow_named_primary_field__await() async {
  p('fixture.dart:27:14 flow_named_primary_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Rnflow_named_primary_field__then.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:37:3 Rnflow_named_primary_field__then.make');
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__then.make(a).x;
  return r;
}

Future<void> flow_named_primary_field__then() async {
  p('fixture.dart:50:14 flow_named_primary_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Rnflow_named_primary_field__listen.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:61:3 Rnflow_named_primary_field__listen.make');
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__listen.make(a).x;
  return r;
}

Future<void> flow_named_primary_field__listen() async {
  p('fixture.dart:74:14 flow_named_primary_field__listen');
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

class Rnflow_named_primary_field__listen_async.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:94:3 Rnflow_named_primary_field__listen_async.make');
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:99:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__listen_async.make(a).x;
  return r;
}

Future<void> flow_named_primary_field__listen_async() async {
  p('fixture.dart:107:14 flow_named_primary_field__listen_async');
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

class Rnflow_named_primary_field__awaitfor.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:127:3 Rnflow_named_primary_field__awaitfor.make');
  }
}

Future<void> flow_named_primary_field__awaitfor() async {
  p('fixture.dart:132:14 flow_named_primary_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__awaitfor.make(a).x;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Rnctrl_1__await.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:149:3 Rnctrl_1__await.make');
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__await.make(a).x;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Rnctrl_1__then.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:172:3 Rnctrl_1__then.make');
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__then.make(a).x;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Rnctrl_1__listen.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:196:3 Rnctrl_1__listen.make');
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:201:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__listen.make(a).x;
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

class Rnctrl_1__listen_async.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:229:3 Rnctrl_1__listen_async.make');
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:234:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__listen_async.make(a).x;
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

class Rnctrl_1__awaitfor.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:262:3 Rnctrl_1__awaitfor.make');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:267:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__awaitfor.make(a).x;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__await': flow_named_primary_field__await, 'flow_named_primary_field__then': flow_named_primary_field__then, 'flow_named_primary_field__listen': flow_named_primary_field__listen, 'flow_named_primary_field__listen_async': flow_named_primary_field__listen_async, 'flow_named_primary_field__awaitfor': flow_named_primary_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
