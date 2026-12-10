import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:16:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__await() async {
  p('fixture.dart:24:14 flow_localfn_capture__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:31:13 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:36:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__then() async {
  p('fixture.dart:44:14 flow_localfn_capture__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:52:13 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:57:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__listen() async {
  p('fixture.dart:65:14 flow_localfn_capture__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:70:68 func-lit');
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
  p('fixture.dart:82:13 ctxListenAE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:87:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> flow_localfn_capture__listen_async() async {
  p('fixture.dart:95:14 flow_localfn_capture__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_localfn_capture__awaitfor() async {
  p('fixture.dart:112:14 flow_localfn_capture__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:121:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:131:13 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:136:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:151:13 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:156:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:172:13 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:177:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:190:68 func-lit');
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
  p('fixture.dart:202:13 ctxListenAC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:207:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:215:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:220:68 func-lit');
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
  p('fixture.dart:232:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:241:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__await': flow_localfn_capture__await, 'flow_localfn_capture__then': flow_localfn_capture__then, 'flow_localfn_capture__listen': flow_localfn_capture__listen, 'flow_localfn_capture__listen_async': flow_localfn_capture__listen_async, 'flow_localfn_capture__awaitfor': flow_localfn_capture__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
