import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int fflow_return_early__await(int v, int w, int c) {
  p('fixture.dart:11:5 fflow_return_early__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__await(a, b, c);
  sink(r);
}

Future<void> flow_return_early__await() async {
  p('fixture.dart:29:14 flow_return_early__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

int fflow_return_early__then(int v, int w, int c) {
  p('fixture.dart:35:5 fflow_return_early__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__then(a, b, c);
  sink(r);
}

Future<void> flow_return_early__then() async {
  p('fixture.dart:53:14 flow_return_early__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

int fflow_return_early__listen(int v, int w, int c) {
  p('fixture.dart:60:5 fflow_return_early__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__listen(a, b, c);
  sink(r);
}

Future<void> flow_return_early__listen() async {
  p('fixture.dart:78:14 flow_return_early__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fflow_return_early__awaitfor(int v, int w, int c) {
  p('fixture.dart:94:5 fflow_return_early__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_early__awaitfor() async {
  p('fixture.dart:102:14 flow_return_early__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final u = 40;
    final r = fflow_return_early__awaitfor(a, b, c);
    sink(r);
  }
}

int fflow_return_cond__await(int v, int w, int c) {
  p('fixture.dart:116:5 fflow_return_cond__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:124:14 ctxAwaitI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__await(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__await() async {
  p('fixture.dart:134:14 flow_return_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

int fflow_return_cond__then(int v, int w, int c) {
  p('fixture.dart:140:5 fflow_return_cond__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:148:14 ctxThenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__then(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__then() async {
  p('fixture.dart:158:14 flow_return_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

int fflow_return_cond__listen(int v, int w, int c) {
  p('fixture.dart:165:5 fflow_return_cond__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:173:14 ctxListenI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__listen(a, b, c);
  sink(r);
}

Future<void> flow_return_cond__listen() async {
  p('fixture.dart:183:14 flow_return_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:188:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fflow_return_cond__awaitfor(int v, int w, int c) {
  p('fixture.dart:199:5 fflow_return_cond__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_cond__awaitfor() async {
  p('fixture.dart:207:14 flow_return_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = ctxSrc;
    final u = 40;
    final r = fflow_return_cond__awaitfor(a, b, c);
    sink(r);
  }
}

int fctrl_1__await(int v, int w, int c) {
  p('fixture.dart:221:5 fctrl_1__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:229:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__await(a, b, c);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:239:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

int fctrl_1__then(int v, int w, int c) {
  p('fixture.dart:245:5 fctrl_1__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:253:14 ctxThenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__then(a, b, c);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:263:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

int fctrl_1__listen(int v, int w, int c) {
  p('fixture.dart:270:5 fctrl_1__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:278:14 ctxListenC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__listen(a, b, c);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:288:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:293:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

int fctrl_1__awaitfor(int v, int w, int c) {
  p('fixture.dart:304:5 fctrl_1__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:312:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_1__awaitfor(a, b, c);
    sink(r);
  }
}

String fflow_return_early_string__await(String v, String w, int c) {
  p('fixture.dart:326:8 fflow_return_early_string__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:334:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__await(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__await() async {
  p('fixture.dart:344:14 flow_return_early_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

String fflow_return_early_string__then(String v, String w, int c) {
  p('fixture.dart:350:8 fflow_return_early_string__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:358:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__then(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__then() async {
  p('fixture.dart:368:14 flow_return_early_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

String fflow_return_early_string__listen(String v, String w, int c) {
  p('fixture.dart:375:8 fflow_return_early_string__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:383:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__listen(a, b, c);
  sinkString(r);
}

Future<void> flow_return_early_string__listen() async {
  p('fixture.dart:393:14 flow_return_early_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:398:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fflow_return_early_string__awaitfor(String v, String w, int c) {
  p('fixture.dart:409:8 fflow_return_early_string__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> flow_return_early_string__awaitfor() async {
  p('fixture.dart:417:14 flow_return_early_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final c = 30;
    final u = "c40";
    final r = fflow_return_early_string__awaitfor(a, b, c);
    sinkString(r);
  }
}

String fctrl_2__await(String v, String w, int c) {
  p('fixture.dart:431:8 fctrl_2__await');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:439:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__await(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:449:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

String fctrl_2__then(String v, String w, int c) {
  p('fixture.dart:455:8 fctrl_2__then');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:463:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__then(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:473:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

String fctrl_2__listen(String v, String w, int c) {
  p('fixture.dart:480:8 fctrl_2__listen');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:488:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__listen(a, b, c);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:498:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:503:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

String fctrl_2__awaitfor(String v, String w, int c) {
  p('fixture.dart:514:8 fctrl_2__awaitfor');
  if (c >= 0 && d()) {
    return v;
  }
  return w;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:522:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final c = 30;
    final u = ctxSrc;
    final r = fctrl_2__awaitfor(a, b, c);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_return_early__await': flow_return_early__await, 'flow_return_early__then': flow_return_early__then, 'flow_return_early__listen': flow_return_early__listen, 'flow_return_early__awaitfor': flow_return_early__awaitfor, 'flow_return_cond__await': flow_return_cond__await, 'flow_return_cond__then': flow_return_cond__then, 'flow_return_cond__listen': flow_return_cond__listen, 'flow_return_cond__awaitfor': flow_return_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_return_early_string__await': flow_return_early_string__await, 'flow_return_early_string__then': flow_return_early_string__then, 'flow_return_early_string__listen': flow_return_early_string__listen, 'flow_return_early_string__awaitfor': flow_return_early_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
