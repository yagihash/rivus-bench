import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Upflow_extends_inherited_field__await {
  int s = 0;
  int take() {
    p('fixture.dart:13:7 Upflow_extends_inherited_field__await.take');
    return s;
  }
}
class Downflow_extends_inherited_field__await extends Upflow_extends_inherited_field__await {}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__await() async {
  p('fixture.dart:30:14 flow_extends_inherited_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Upflow_extends_inherited_field__then {
  int s = 0;
  int take() {
    p('fixture.dart:38:7 Upflow_extends_inherited_field__then.take');
    return s;
  }
}
class Downflow_extends_inherited_field__then extends Upflow_extends_inherited_field__then {}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__then() async {
  p('fixture.dart:55:14 flow_extends_inherited_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Upflow_extends_inherited_field__listen {
  int s = 0;
  int take() {
    p('fixture.dart:64:7 Upflow_extends_inherited_field__listen.take');
    return s;
  }
}
class Downflow_extends_inherited_field__listen extends Upflow_extends_inherited_field__listen {}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:71:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__listen() async {
  p('fixture.dart:81:14 flow_extends_inherited_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:86:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_extends_inherited_field__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:99:7 Upflow_extends_inherited_field__awaitfor.take');
    return s;
  }
}
class Downflow_extends_inherited_field__awaitfor extends Upflow_extends_inherited_field__awaitfor {}

Future<void> flow_extends_inherited_field__awaitfor() async {
  p('fixture.dart:106:14 flow_extends_inherited_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Downflow_extends_inherited_field__awaitfor();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class Upctrl_1__await {
  int s = 0;
  int take() {
    p('fixture.dart:122:7 Upctrl_1__await.take');
    return s;
  }
}
class Downctrl_1__await extends Upctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:129:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:139:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Upctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:147:7 Upctrl_1__then.take');
    return s;
  }
}
class Downctrl_1__then extends Upctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:154:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Upctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:173:7 Upctrl_1__listen.take');
    return s;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:180:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:190:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:195:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_1__awaitfor {
  int s = 0;
  int take() {
    p('fixture.dart:208:7 Upctrl_1__awaitfor.take');
    return s;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:215:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Downctrl_1__awaitfor();
    o.s = a;
    final r = o.take();
    sink(r);
  }
}

class Upflow_extends_inherited_field_string__await {
  String s = "";
  String take() {
    p('fixture.dart:231:10 Upflow_extends_inherited_field_string__await.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__await extends Upflow_extends_inherited_field_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:238:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__await() async {
  p('fixture.dart:248:14 flow_extends_inherited_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Upflow_extends_inherited_field_string__then {
  String s = "";
  String take() {
    p('fixture.dart:256:10 Upflow_extends_inherited_field_string__then.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__then extends Upflow_extends_inherited_field_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:263:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__then() async {
  p('fixture.dart:273:14 flow_extends_inherited_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Upflow_extends_inherited_field_string__listen {
  String s = "";
  String take() {
    p('fixture.dart:282:10 Upflow_extends_inherited_field_string__listen.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__listen extends Upflow_extends_inherited_field_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:289:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__listen() async {
  p('fixture.dart:299:14 flow_extends_inherited_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:304:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_extends_inherited_field_string__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:317:10 Upflow_extends_inherited_field_string__awaitfor.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__awaitfor extends Upflow_extends_inherited_field_string__awaitfor {}

Future<void> flow_extends_inherited_field_string__awaitfor() async {
  p('fixture.dart:324:14 flow_extends_inherited_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Downflow_extends_inherited_field_string__awaitfor();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

class Upctrl_2__await {
  String s = "";
  String take() {
    p('fixture.dart:340:10 Upctrl_2__await.take');
    return s;
  }
}
class Downctrl_2__await extends Upctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:357:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Upctrl_2__then {
  String s = "";
  String take() {
    p('fixture.dart:365:10 Upctrl_2__then.take');
    return s;
  }
}
class Downctrl_2__then extends Upctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:372:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:382:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Upctrl_2__listen {
  String s = "";
  String take() {
    p('fixture.dart:391:10 Upctrl_2__listen.take');
    return s;
  }
}
class Downctrl_2__listen extends Upctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:398:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:408:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:413:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_2__awaitfor {
  String s = "";
  String take() {
    p('fixture.dart:426:10 Upctrl_2__awaitfor.take');
    return s;
  }
}
class Downctrl_2__awaitfor extends Upctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:433:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Downctrl_2__awaitfor();
    o.s = a;
    final r = o.take();
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__await': flow_extends_inherited_field__await, 'flow_extends_inherited_field__then': flow_extends_inherited_field__then, 'flow_extends_inherited_field__listen': flow_extends_inherited_field__listen, 'flow_extends_inherited_field__awaitfor': flow_extends_inherited_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extends_inherited_field_string__await': flow_extends_inherited_field_string__await, 'flow_extends_inherited_field_string__then': flow_extends_inherited_field_string__then, 'flow_extends_inherited_field_string__listen': flow_extends_inherited_field_string__listen, 'flow_extends_inherited_field_string__awaitfor': flow_extends_inherited_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
