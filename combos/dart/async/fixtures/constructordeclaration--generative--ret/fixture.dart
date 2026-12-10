import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ptflow_generative_arg_field__await {
  final int w;

  Ptflow_generative_arg_field__await(int v) : w = v {
    p('fixture.dart:14:3 Ptflow_generative_arg_field__await');
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__await(a).w;
  return r;
}

Future<void> flow_generative_arg_field__await() async {
  p('fixture.dart:27:14 flow_generative_arg_field__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Ptflow_generative_arg_field__then {
  final int w;

  Ptflow_generative_arg_field__then(int v) : w = v {
    p('fixture.dart:37:3 Ptflow_generative_arg_field__then');
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:42:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__then(a).w;
  return r;
}

Future<void> flow_generative_arg_field__then() async {
  p('fixture.dart:50:14 flow_generative_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Ptflow_generative_arg_field__listen {
  final int w;

  Ptflow_generative_arg_field__listen(int v) : w = v {
    p('fixture.dart:61:3 Ptflow_generative_arg_field__listen');
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:66:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__listen(a).w;
  return r;
}

Future<void> flow_generative_arg_field__listen() async {
  p('fixture.dart:74:14 flow_generative_arg_field__listen');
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

class Ptflow_generative_arg_field__listen_async {
  final int w;

  Ptflow_generative_arg_field__listen_async(int v) : w = v {
    p('fixture.dart:94:3 Ptflow_generative_arg_field__listen_async');
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:99:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final r = Ptflow_generative_arg_field__listen_async(a).w;
  return r;
}

Future<void> flow_generative_arg_field__listen_async() async {
  p('fixture.dart:107:14 flow_generative_arg_field__listen_async');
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

class Ptflow_generative_arg_field__awaitfor {
  final int w;

  Ptflow_generative_arg_field__awaitfor(int v) : w = v {
    p('fixture.dart:127:3 Ptflow_generative_arg_field__awaitfor');
  }
}

Future<void> flow_generative_arg_field__awaitfor() async {
  p('fixture.dart:132:14 flow_generative_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Ptflow_generative_arg_field__awaitfor(a).w;
    ctxGot = r;
  }
  sink(ctxGot);
}

class Ptctrl_1__await {
  final int w;

  Ptctrl_1__await(int v) : w = v {
    p('fixture.dart:149:3 Ptctrl_1__await');
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:154:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__await(a).w;
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:162:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Ptctrl_1__then {
  final int w;

  Ptctrl_1__then(int v) : w = v {
    p('fixture.dart:172:3 Ptctrl_1__then');
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:177:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__then(a).w;
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:185:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Ptctrl_1__listen {
  final int w;

  Ptctrl_1__listen(int v) : w = v {
    p('fixture.dart:196:3 Ptctrl_1__listen');
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:201:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__listen(a).w;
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

class Ptctrl_1__listen_async {
  final int w;

  Ptctrl_1__listen_async(int v) : w = v {
    p('fixture.dart:229:3 Ptctrl_1__listen_async');
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:234:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final r = Ptctrl_1__listen_async(a).w;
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

class Ptctrl_1__awaitfor {
  final int w;

  Ptctrl_1__awaitfor(int v) : w = v {
    p('fixture.dart:262:3 Ptctrl_1__awaitfor');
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
    final r = Ptctrl_1__awaitfor(a).w;
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field__await': flow_generative_arg_field__await, 'flow_generative_arg_field__then': flow_generative_arg_field__then, 'flow_generative_arg_field__listen': flow_generative_arg_field__listen, 'flow_generative_arg_field__listen_async': flow_generative_arg_field__listen_async, 'flow_generative_arg_field__awaitfor': flow_generative_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
