import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field__await {
  final int b;

  Rcflow_redirect_arg_field__await(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__await.named(int y) : b = y {
    p('fixture.dart:17:36 Rcflow_redirect_arg_field__await.named');
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__await(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__await() async {
  p('fixture.dart:30:14 flow_redirect_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__then {
  final int b;

  Rcflow_redirect_arg_field__then(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__then.named(int y) : b = y {
    p('fixture.dart:43:35 Rcflow_redirect_arg_field__then.named');
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__then(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__then() async {
  p('fixture.dart:56:14 flow_redirect_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Rcflow_redirect_arg_field__listen {
  final int b;

  Rcflow_redirect_arg_field__listen(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__listen.named(int y) : b = y {
    p('fixture.dart:70:37 Rcflow_redirect_arg_field__listen.named');
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:75:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__listen(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__listen() async {
  p('fixture.dart:83:14 flow_redirect_arg_field__listen');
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

class Rcflow_redirect_arg_field__listen_async {
  final int b;

  Rcflow_redirect_arg_field__listen_async(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__listen_async.named(int y) : b = y {
    p('fixture.dart:106:43 Rcflow_redirect_arg_field__listen_async.named');
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:111:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__listen_async(a).b;
  return r;
}

Future<void> flow_redirect_arg_field__listen_async() async {
  p('fixture.dart:119:14 flow_redirect_arg_field__listen_async');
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

class Rcflow_redirect_arg_field__awaitfor {
  final int b;

  Rcflow_redirect_arg_field__awaitfor(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__awaitfor.named(int y) : b = y {
    p('fixture.dart:142:39 Rcflow_redirect_arg_field__awaitfor.named');
  }
}

Future<void> flow_redirect_arg_field__awaitfor() async {
  p('fixture.dart:147:14 flow_redirect_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__awaitfor(a).b;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Rcctrl_1__await {
  final int b;

  Rcctrl_1__await(int v)
      : this.named(v);

  Rcctrl_1__await.named(int y) : b = y {
    p('fixture.dart:167:19 Rcctrl_1__await.named');
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:172:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__await(a).b;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:180:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Rcctrl_1__then {
  final int b;

  Rcctrl_1__then(int v)
      : this.named(v);

  Rcctrl_1__then.named(int y) : b = y {
    p('fixture.dart:193:18 Rcctrl_1__then.named');
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:198:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__then(a).b;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:206:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Rcctrl_1__listen {
  final int b;

  Rcctrl_1__listen(int v)
      : this.named(v);

  Rcctrl_1__listen.named(int y) : b = y {
    p('fixture.dart:220:20 Rcctrl_1__listen.named');
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:225:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__listen(a).b;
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

class Rcctrl_1__listen_async {
  final int b;

  Rcctrl_1__listen_async(int v)
      : this.named(v);

  Rcctrl_1__listen_async.named(int y) : b = y {
    p('fixture.dart:256:26 Rcctrl_1__listen_async.named');
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:261:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__listen_async(a).b;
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

class Rcctrl_1__awaitfor {
  final int b;

  Rcctrl_1__awaitfor(int v)
      : this.named(v);

  Rcctrl_1__awaitfor.named(int y) : b = y {
    p('fixture.dart:292:22 Rcctrl_1__awaitfor.named');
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
    final r = Rcctrl_1__awaitfor(a).b;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__await': flow_redirect_arg_field__await, 'flow_redirect_arg_field__then': flow_redirect_arg_field__then, 'flow_redirect_arg_field__listen': flow_redirect_arg_field__listen, 'flow_redirect_arg_field__listen_async': flow_redirect_arg_field__listen_async, 'flow_redirect_arg_field__awaitfor': flow_redirect_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
