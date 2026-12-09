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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:19:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_body_field_write_read__await() async {
  p('fixture.dart:29:14 flow_body_field_write_read__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Slotflow_body_field_write_read__then {
  int s = 0;
  int take() {
    p('fixture.dart:37:7 Slotflow_body_field_write_read__then.take');
    return s;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:43:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_body_field_write_read__then() async {
  p('fixture.dart:53:14 flow_body_field_write_read__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Slotflow_body_field_write_read__listen {
  int s = 0;
  int take() {
    p('fixture.dart:62:7 Slotflow_body_field_write_read__listen.take');
    return s;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:68:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_body_field_write_read__listen() async {
  p('fixture.dart:78:14 flow_body_field_write_read__listen');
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

class Slotflow_body_field_write_read__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:96:7 Slotflow_body_field_write_read__awaitfor.take');
    return s;
  }
}

Future<void> flow_body_field_write_read__awaitfor() async {
  p('fixture.dart:102:14 flow_body_field_write_read__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Slotflow_body_field_write_read__awaitfor();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class Slotctrl_1__await {
  int s = 0;
  int take() {
    p('fixture.dart:118:7 Slotctrl_1__await.take');
    return s;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Slotctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:142:7 Slotctrl_1__then.take');
    return s;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:148:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:158:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Slotctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:167:7 Slotctrl_1__listen.take');
    return s;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:173:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:183:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:188:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Slotctrl_1__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:201:7 Slotctrl_1__awaitfor.take');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:207:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Slotctrl_1__awaitfor();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class Slotflow_body_field_write_read_string__await {
  String s = "";
  String take() {
    p('fixture.dart:223:10 Slotflow_body_field_write_read_string__await.take');
    return s;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:229:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__await() async {
  p('fixture.dart:239:14 flow_body_field_write_read_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Slotflow_body_field_write_read_string__then {
  String s = "";
  String take() {
    p('fixture.dart:247:10 Slotflow_body_field_write_read_string__then.take');
    return s;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:253:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__then() async {
  p('fixture.dart:263:14 flow_body_field_write_read_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Slotflow_body_field_write_read_string__listen {
  String s = "";
  String take() {
    p('fixture.dart:272:10 Slotflow_body_field_write_read_string__listen.take');
    return s;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:278:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__listen() async {
  p('fixture.dart:288:14 flow_body_field_write_read_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:293:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Slotflow_body_field_write_read_string__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:306:10 Slotflow_body_field_write_read_string__awaitfor.take');
    return s;
  }
}

Future<void> flow_body_field_write_read_string__awaitfor() async {
  p('fixture.dart:312:14 flow_body_field_write_read_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Slotflow_body_field_write_read_string__awaitfor();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class Slotctrl_2__await {
  String s = "";
  String take() {
    p('fixture.dart:328:10 Slotctrl_2__await.take');
    return s;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:334:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:344:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Slotctrl_2__then {
  String s = "";
  String take() {
    p('fixture.dart:352:10 Slotctrl_2__then.take');
    return s;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:358:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:368:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Slotctrl_2__listen {
  String s = "";
  String take() {
    p('fixture.dart:377:10 Slotctrl_2__listen.take');
    return s;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:383:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:393:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:398:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Slotctrl_2__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:411:10 Slotctrl_2__awaitfor.take');
    return s;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:417:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Slotctrl_2__awaitfor();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_body_field_write_read__await': flow_body_field_write_read__await, 'flow_body_field_write_read__then': flow_body_field_write_read__then, 'flow_body_field_write_read__listen': flow_body_field_write_read__listen, 'flow_body_field_write_read__awaitfor': flow_body_field_write_read__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_body_field_write_read_string__await': flow_body_field_write_read_string__await, 'flow_body_field_write_read_string__then': flow_body_field_write_read_string__then, 'flow_body_field_write_read_string__listen': flow_body_field_write_read_string__listen, 'flow_body_field_write_read_string__awaitfor': flow_body_field_write_read_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
