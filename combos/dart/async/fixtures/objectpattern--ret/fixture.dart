import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_objpat_getter__await() async {
  p('fixture.dart:22:14 flow_objpat_getter__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:29:13 ctxThenI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_objpat_getter__then() async {
  p('fixture.dart:40:14 flow_objpat_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:48:13 ctxListenI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_objpat_getter__listen() async {
  p('fixture.dart:59:14 flow_objpat_getter__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:64:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<int> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:76:13 ctxListenAI');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_objpat_getter__listen_async() async {
  p('fixture.dart:87:14 flow_objpat_getter__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:92:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_objpat_getter__awaitfor() async {
  p('fixture.dart:104:14 flow_objpat_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var ctxRes = 0;
    final l = [10, ctxSrc];
    final u = 30;
    if (l case List(last: var v)) {
      ctxRes = v;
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
  if (l case List(last: var v)) {
    ctxRes = v;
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
  if (l case List(last: var v)) {
    ctxRes = v;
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
  if (l case List(last: var v)) {
    ctxRes = v;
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
  if (l case List(last: var v)) {
    ctxRes = v;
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
    if (l case List(last: var v)) {
      ctxRes = v;
    }
    ctxGot = ctxRes;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_objpat_getter__await': flow_objpat_getter__await, 'flow_objpat_getter__then': flow_objpat_getter__then, 'flow_objpat_getter__listen': flow_objpat_getter__listen, 'flow_objpat_getter__listen_async': flow_objpat_getter__listen_async, 'flow_objpat_getter__awaitfor': flow_objpat_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
