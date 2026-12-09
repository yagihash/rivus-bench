import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:18:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> flow_capture_read__await() async {
  p('fixture.dart:27:14 flow_capture_read__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:34:13 ctxThenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:41:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> flow_capture_read__then() async {
  p('fixture.dart:50:14 flow_capture_read__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:13 ctxListenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:65:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> flow_capture_read__listen() async {
  p('fixture.dart:74:14 flow_capture_read__listen');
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

Future<void> flow_capture_read__awaitfor() async {
  p('fixture.dart:91:14 flow_capture_read__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:102:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    ctxGot = r + n;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:113:13 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:120:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:136:13 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:143:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:152:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:160:13 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:167:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:176:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:181:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:193:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:204:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    ctxGot = r + n;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__await': flow_capture_read__await, 'flow_capture_read__then': flow_capture_read__then, 'flow_capture_read__listen': flow_capture_read__listen, 'flow_capture_read__awaitfor': flow_capture_read__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
