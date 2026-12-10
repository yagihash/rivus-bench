import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter__await {
  final int a;
  final int b;
  const Kflow_const_arg_getter__await(this.a) : b = 0;

  int get sum {
    p('fixture.dart:16:11 Kflow_const_arg_getter__await.sum');
    return a + b;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__await(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__await() async {
  p('fixture.dart:30:14 flow_const_arg_getter__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Kflow_const_arg_getter__then {
  final int a;
  final int b;
  const Kflow_const_arg_getter__then(this.a) : b = 0;

  int get sum {
    p('fixture.dart:42:11 Kflow_const_arg_getter__then.sum');
    return a + b;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__then(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__then() async {
  p('fixture.dart:56:14 flow_const_arg_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Kflow_const_arg_getter__listen {
  final int a;
  final int b;
  const Kflow_const_arg_getter__listen(this.a) : b = 0;

  int get sum {
    p('fixture.dart:69:11 Kflow_const_arg_getter__listen.sum');
    return a + b;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__listen(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__listen() async {
  p('fixture.dart:83:14 flow_const_arg_getter__listen');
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

class Kflow_const_arg_getter__listen_async {
  final int a;
  final int b;
  const Kflow_const_arg_getter__listen_async(this.a) : b = 0;

  int get sum {
    p('fixture.dart:105:11 Kflow_const_arg_getter__listen_async.sum');
    return a + b;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:111:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__listen_async(a).sum;
  return r;
}

Future<void> flow_const_arg_getter__listen_async() async {
  p('fixture.dart:119:14 flow_const_arg_getter__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:124:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Kflow_const_arg_getter__awaitfor {
  final int a;
  final int b;
  const Kflow_const_arg_getter__awaitfor(this.a) : b = 0;

  int get sum {
    p('fixture.dart:141:11 Kflow_const_arg_getter__awaitfor.sum');
    return a + b;
  }
}

Future<void> flow_const_arg_getter__awaitfor() async {
  p('fixture.dart:147:14 flow_const_arg_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__awaitfor(a).sum;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Kctrl_1__await {
  final int a;
  final int b;
  const Kctrl_1__await(this.a) : b = 0;

  int get sum {
    p('fixture.dart:166:11 Kctrl_1__await.sum');
    return a + b;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:172:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__await(a).sum;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:180:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Kctrl_1__then {
  final int a;
  final int b;
  const Kctrl_1__then(this.a) : b = 0;

  int get sum {
    p('fixture.dart:192:11 Kctrl_1__then.sum');
    return a + b;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:198:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__then(a).sum;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:206:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Kctrl_1__listen {
  final int a;
  final int b;
  const Kctrl_1__listen(this.a) : b = 0;

  int get sum {
    p('fixture.dart:219:11 Kctrl_1__listen.sum');
    return a + b;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:225:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__listen(a).sum;
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:233:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Kctrl_1__listen_async {
  final int a;
  final int b;
  const Kctrl_1__listen_async(this.a) : b = 0;

  int get sum {
    p('fixture.dart:255:11 Kctrl_1__listen_async.sum');
    return a + b;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:261:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__listen_async(a).sum;
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:269:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:274:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Kctrl_1__awaitfor {
  final int a;
  final int b;
  const Kctrl_1__awaitfor(this.a) : b = 0;

  int get sum {
    p('fixture.dart:291:11 Kctrl_1__awaitfor.sum');
    return a + b;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:297:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__awaitfor(a).sum;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__await': flow_const_arg_getter__await, 'flow_const_arg_getter__then': flow_const_arg_getter__then, 'flow_const_arg_getter__listen': flow_const_arg_getter__listen, 'flow_const_arg_getter__listen_async': flow_const_arg_getter__listen_async, 'flow_const_arg_getter__awaitfor': flow_const_arg_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
