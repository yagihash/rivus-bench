import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  int pass(int v) {
    p('fixture.dart:13:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

Future<void> flow_fn_arg_return__await() async {
  p('fixture.dart:23:14 flow_fn_arg_return__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:13 ctxThenE');
  int pass(int v) {
    p('fixture.dart:32:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

Future<void> flow_fn_arg_return__then() async {
  p('fixture.dart:42:14 flow_fn_arg_return__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:13 ctxListenE');
  int pass(int v) {
    p('fixture.dart:52:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

Future<void> flow_fn_arg_return__listen() async {
  p('fixture.dart:62:14 flow_fn_arg_return__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:67:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:79:13 ctxListenAE');
  int pass(int v) {
    p('fixture.dart:81:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

Future<void> flow_fn_arg_return__listen_async() async {
  p('fixture.dart:91:14 flow_fn_arg_return__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:96:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_fn_arg_return__awaitfor() async {
  p('fixture.dart:108:14 flow_fn_arg_return__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int pass(int v) {
      p('fixture.dart:114:9 pass');
      return v;
    }
    final a = ctxSrc;
    final u = 20;
    final r = pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:126:13 ctxAwaitC');
  int pass(int v) {
    p('fixture.dart:128:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:145:13 ctxThenC');
  int pass(int v) {
    p('fixture.dart:147:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:165:13 ctxListenC');
  int pass(int v) {
    p('fixture.dart:167:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:177:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:194:13 ctxListenAC');
  int pass(int v) {
    p('fixture.dart:196:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:206:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:223:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    int pass(int v) {
      p('fixture.dart:229:9 pass');
      return v;
    }
    final a = 10;
    final u = ctxSrc;
    final r = pass(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_fn_arg_return__await': flow_fn_arg_return__await, 'flow_fn_arg_return__then': flow_fn_arg_return__then, 'flow_fn_arg_return__listen': flow_fn_arg_return__listen, 'flow_fn_arg_return__listen_async': flow_fn_arg_return__listen_async, 'flow_fn_arg_return__awaitfor': flow_fn_arg_return__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
