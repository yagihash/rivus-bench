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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Slotflow_body_field_write_read__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:91:7 Slotflow_body_field_write_read__awaitfor.take');
    return s;
  }
}

Future<void> flow_body_field_write_read__awaitfor() async {
  p('fixture.dart:97:14 flow_body_field_write_read__awaitfor');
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
    p('fixture.dart:113:7 Slotctrl_1__await.take');
    return s;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:119:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:129:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Slotctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:137:7 Slotctrl_1__then.take');
    return s;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:143:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:153:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Slotctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:162:7 Slotctrl_1__listen.take');
    return s;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:168:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:178:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Slotctrl_1__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:191:7 Slotctrl_1__awaitfor.take');
    return s;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:197:14 ctrl_1__awaitfor');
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
    p('fixture.dart:213:10 Slotflow_body_field_write_read_string__await.take');
    return s;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:219:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__await() async {
  p('fixture.dart:229:14 flow_body_field_write_read_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Slotflow_body_field_write_read_string__then {
  String s = "";
  String take() {
    p('fixture.dart:237:10 Slotflow_body_field_write_read_string__then.take');
    return s;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:243:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__then() async {
  p('fixture.dart:253:14 flow_body_field_write_read_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Slotflow_body_field_write_read_string__listen {
  String s = "";
  String take() {
    p('fixture.dart:262:10 Slotflow_body_field_write_read_string__listen.take');
    return s;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:268:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_body_field_write_read_string__listen() async {
  p('fixture.dart:278:14 flow_body_field_write_read_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Slotflow_body_field_write_read_string__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:291:10 Slotflow_body_field_write_read_string__awaitfor.take');
    return s;
  }
}

Future<void> flow_body_field_write_read_string__awaitfor() async {
  p('fixture.dart:297:14 flow_body_field_write_read_string__awaitfor');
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
    p('fixture.dart:313:10 Slotctrl_2__await.take');
    return s;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:319:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:329:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Slotctrl_2__then {
  String s = "";
  String take() {
    p('fixture.dart:337:10 Slotctrl_2__then.take');
    return s;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:343:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:353:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Slotctrl_2__listen {
  String s = "";
  String take() {
    p('fixture.dart:362:10 Slotctrl_2__listen.take');
    return s;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:368:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:378:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Slotctrl_2__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:391:10 Slotctrl_2__awaitfor.take');
    return s;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:397:14 ctrl_2__awaitfor');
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
