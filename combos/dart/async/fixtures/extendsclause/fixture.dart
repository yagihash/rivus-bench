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

class Upflow_extends_inherited_field__listen_async {
  int s = 0;
  int take() {
    p('fixture.dart:99:7 Upflow_extends_inherited_field__listen_async.take');
    return s;
  }
}
class Downflow_extends_inherited_field__listen_async extends Upflow_extends_inherited_field__listen_async {}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:106:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__listen_async();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> flow_extends_inherited_field__listen_async() async {
  p('fixture.dart:116:14 flow_extends_inherited_field__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:121:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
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
    p('fixture.dart:134:7 Upflow_extends_inherited_field__awaitfor.take');
    return s;
  }
}
class Downflow_extends_inherited_field__awaitfor extends Upflow_extends_inherited_field__awaitfor {}

Future<void> flow_extends_inherited_field__awaitfor() async {
  p('fixture.dart:141:14 flow_extends_inherited_field__awaitfor');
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
    p('fixture.dart:157:7 Upctrl_1__await.take');
    return s;
  }
}
class Downctrl_1__await extends Upctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:164:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__await();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:174:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Upctrl_1__then {
  int s = 0;
  int take() {
    p('fixture.dart:182:7 Upctrl_1__then.take');
    return s;
  }
}
class Downctrl_1__then extends Upctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__then();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:199:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Upctrl_1__listen {
  int s = 0;
  int take() {
    p('fixture.dart:208:7 Upctrl_1__listen.take');
    return s;
  }
}
class Downctrl_1__listen extends Upctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:215:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_1__listen_async {
  int s = 0;
  int take() {
    p('fixture.dart:243:7 Upctrl_1__listen_async.take');
    return s;
  }
}
class Downctrl_1__listen_async extends Upctrl_1__listen_async {}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:250:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__listen_async();
  o.s = a;
  final r = o.take();
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:260:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:265:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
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
    p('fixture.dart:278:7 Upctrl_1__awaitfor.take');
    return s;
  }
}
class Downctrl_1__awaitfor extends Upctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:285:14 ctrl_1__awaitfor');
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
    p('fixture.dart:301:10 Upflow_extends_inherited_field_string__await.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__await extends Upflow_extends_inherited_field_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:308:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__await() async {
  p('fixture.dart:318:14 flow_extends_inherited_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Upflow_extends_inherited_field_string__then {
  String s = "";
  String take() {
    p('fixture.dart:326:10 Upflow_extends_inherited_field_string__then.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__then extends Upflow_extends_inherited_field_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:333:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__then() async {
  p('fixture.dart:343:14 flow_extends_inherited_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Upflow_extends_inherited_field_string__listen {
  String s = "";
  String take() {
    p('fixture.dart:352:10 Upflow_extends_inherited_field_string__listen.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__listen extends Upflow_extends_inherited_field_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:359:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__listen() async {
  p('fixture.dart:369:14 flow_extends_inherited_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:374:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upflow_extends_inherited_field_string__listen_async {
  String s = "";
  String take() {
    p('fixture.dart:387:10 Upflow_extends_inherited_field_string__listen_async.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__listen_async extends Upflow_extends_inherited_field_string__listen_async {}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:394:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__listen_async();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> flow_extends_inherited_field_string__listen_async() async {
  p('fixture.dart:404:14 flow_extends_inherited_field_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:409:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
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
    p('fixture.dart:422:10 Upflow_extends_inherited_field_string__awaitfor.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__awaitfor extends Upflow_extends_inherited_field_string__awaitfor {}

Future<void> flow_extends_inherited_field_string__awaitfor() async {
  p('fixture.dart:429:14 flow_extends_inherited_field_string__awaitfor');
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
    p('fixture.dart:445:10 Upctrl_2__await.take');
    return s;
  }
}
class Downctrl_2__await extends Upctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:452:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__await();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:462:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Upctrl_2__then {
  String s = "";
  String take() {
    p('fixture.dart:470:10 Upctrl_2__then.take');
    return s;
  }
}
class Downctrl_2__then extends Upctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:477:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__then();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:487:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Upctrl_2__listen {
  String s = "";
  String take() {
    p('fixture.dart:496:10 Upctrl_2__listen.take');
    return s;
  }
}
class Downctrl_2__listen extends Upctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:503:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:513:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:518:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Upctrl_2__listen_async {
  String s = "";
  String take() {
    p('fixture.dart:531:10 Upctrl_2__listen_async.take');
    return s;
  }
}
class Downctrl_2__listen_async extends Upctrl_2__listen_async {}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:538:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__listen_async();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:548:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:553:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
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
    p('fixture.dart:566:10 Upctrl_2__awaitfor.take');
    return s;
  }
}
class Downctrl_2__awaitfor extends Upctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:573:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_extends_inherited_field__await': flow_extends_inherited_field__await, 'flow_extends_inherited_field__then': flow_extends_inherited_field__then, 'flow_extends_inherited_field__listen': flow_extends_inherited_field__listen, 'flow_extends_inherited_field__listen_async': flow_extends_inherited_field__listen_async, 'flow_extends_inherited_field__awaitfor': flow_extends_inherited_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extends_inherited_field_string__await': flow_extends_inherited_field_string__await, 'flow_extends_inherited_field_string__then': flow_extends_inherited_field_string__then, 'flow_extends_inherited_field_string__listen': flow_extends_inherited_field_string__listen, 'flow_extends_inherited_field_string__listen_async': flow_extends_inherited_field_string__listen_async, 'flow_extends_inherited_field_string__awaitfor': flow_extends_inherited_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
