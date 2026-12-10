import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Slotflow_body_field_write_read__await {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Slotflow_body_field_write_read__await.take');
    return s;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__await();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_body_field_write_read__await() async {
  p('fixture.dart:29:14 flow_body_field_write_read__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

class Slotflow_body_field_write_read__then {
  int s = 0;
  int take() {
    p('fixture.dart:38:7 Slotflow_body_field_write_read__then.take');
    return s;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:44:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__then();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_body_field_write_read__then() async {
  p('fixture.dart:54:14 flow_body_field_write_read__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

class Slotflow_body_field_write_read__listen {
  int s = 0;
  int take() {
    p('fixture.dart:64:7 Slotflow_body_field_write_read__listen.take');
    return s;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__listen();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_body_field_write_read__listen() async {
  p('fixture.dart:80:14 flow_body_field_write_read__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Slotflow_body_field_write_read__listen_async {
  int s = 0;
  int take() {
    p('fixture.dart:99:7 Slotflow_body_field_write_read__listen_async.take');
    return s;
  }
}

Future<int> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:105:13 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__listen_async();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> flow_body_field_write_read__listen_async() async {
  p('fixture.dart:115:14 flow_body_field_write_read__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:120:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Slotflow_body_field_write_read__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:134:7 Slotflow_body_field_write_read__awaitfor.take');
    return s;
  }
}

Future<void> flow_body_field_write_read__awaitfor() async {
  p('fixture.dart:140:14 flow_body_field_write_read__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__awaitfor();
    o.s = a;
    final r = o.take();
    ctxGot = r;
  }
  sink(ctxGot);
}

class Slotctrl_1__await {
  int s = 0;
  int take() {
    p('fixture.dart:158:7 Slotctrl_1__await.take');
    return s;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:164:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__await();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Slotctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:183:7 Slotctrl_1__then.take');
    return s;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:189:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__then();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Slotctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:209:7 Slotctrl_1__listen.take');
    return s;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:215:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__listen();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Slotctrl_1__listen_async {
  int s = 0;
  int take() {
    p('fixture.dart:244:7 Slotctrl_1__listen_async.take');
    return s;
  }
}

Future<int> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:250:13 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__listen_async();
  o.s = a;
  final r = o.take();
  return r;
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenAC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Slotctrl_1__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:279:7 Slotctrl_1__awaitfor.take');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:285:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__awaitfor();
    o.s = a;
    final r = o.take();
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__await': flow_body_field_write_read__await, 'flow_body_field_write_read__then': flow_body_field_write_read__then, 'flow_body_field_write_read__listen': flow_body_field_write_read__listen, 'flow_body_field_write_read__listen_async': flow_body_field_write_read__listen_async, 'flow_body_field_write_read__awaitfor': flow_body_field_write_read__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
