import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> flow_rest_take__await() async {
  p('fixture.dart:22:14 flow_rest_take__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:13 ctxThenE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> flow_rest_take__then() async {
  p('fixture.dart:40:14 flow_rest_take__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:13 ctxListenE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> flow_rest_take__listen() async {
  p('fixture.dart:59:14 flow_rest_take__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:64:68 func-lit');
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
  p('fixture.dart:76:13 ctxListenAE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> flow_rest_take__listen_async() async {
  p('fixture.dart:87:14 flow_rest_take__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:92:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_rest_take__awaitfor() async {
  p('fixture.dart:104:14 flow_rest_take__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case [_, ...var rest]) {
      ctxRes = rest[0];
    }
    ctxGot = ctxRes;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:121:13 ctxAwaitC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:132:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:139:13 ctxThenC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:150:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:158:13 ctxListenC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:169:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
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
  p('fixture.dart:186:13 ctxListenAC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:197:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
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
  p('fixture.dart:214:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var ctxRes = 0;
    final l = [10, 20];
    final u = ctxSrc;
    if (l case [_, ...var rest]) {
      ctxRes = rest[0];
    }
    ctxGot = ctxRes;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_rest_take__await': flow_rest_take__await, 'flow_rest_take__then': flow_rest_take__then, 'flow_rest_take__listen': flow_rest_take__listen, 'flow_rest_take__listen_async': flow_rest_take__listen_async, 'flow_rest_take__awaitfor': flow_rest_take__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
