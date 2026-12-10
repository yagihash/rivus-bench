import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__await {
  int v = 0;
}

extension EoExtflow_extension_override_getter__await on Eoflow_extension_override_getter__await {
  int get peek {
    p('fixture.dart:16:11 EoExtflow_extension_override_getter__await.peek');
    return v;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__await();
  b.v = a;
  final r = EoExtflow_extension_override_getter__await(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__await() async {
  p('fixture.dart:32:14 flow_extension_override_getter__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Eoflow_extension_override_getter__then {
  int v = 0;
}

extension EoExtflow_extension_override_getter__then on Eoflow_extension_override_getter__then {
  int get peek {
    p('fixture.dart:43:11 EoExtflow_extension_override_getter__then.peek');
    return v;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:49:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__then();
  b.v = a;
  final r = EoExtflow_extension_override_getter__then(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__then() async {
  p('fixture.dart:59:14 flow_extension_override_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Eoflow_extension_override_getter__listen {
  int v = 0;
}

extension EoExtflow_extension_override_getter__listen on Eoflow_extension_override_getter__listen {
  int get peek {
    p('fixture.dart:71:11 EoExtflow_extension_override_getter__listen.peek');
    return v;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:77:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__listen();
  b.v = a;
  final r = EoExtflow_extension_override_getter__listen(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__listen() async {
  p('fixture.dart:87:14 flow_extension_override_getter__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:92:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoflow_extension_override_getter__listen_async {
  int v = 0;
}

extension EoExtflow_extension_override_getter__listen_async on Eoflow_extension_override_getter__listen_async {
  int get peek {
    p('fixture.dart:108:11 EoExtflow_extension_override_getter__listen_async.peek');
    return v;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:114:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__listen_async();
  b.v = a;
  final r = EoExtflow_extension_override_getter__listen_async(b).peek;
  sink(r);
}

Future<void> flow_extension_override_getter__listen_async() async {
  p('fixture.dart:124:14 flow_extension_override_getter__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:129:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoflow_extension_override_getter__awaitfor {
  int v = 0;
}

extension EoExtflow_extension_override_getter__awaitfor on Eoflow_extension_override_getter__awaitfor {
  int get peek {
    p('fixture.dart:145:11 EoExtflow_extension_override_getter__awaitfor.peek');
    return v;
  }
}

Future<void> flow_extension_override_getter__awaitfor() async {
  p('fixture.dart:151:14 flow_extension_override_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__awaitfor();
    b.v = a;
    final r = EoExtflow_extension_override_getter__awaitfor(b).peek;
    sink(r);
  }
}

class Eoctrl_1__await {
  int v = 0;
}

extension EoExtctrl_1__await on Eoctrl_1__await {
  int get peek {
    p('fixture.dart:170:11 EoExtctrl_1__await.peek');
    return v;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:176:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__await();
  b.v = a;
  final r = EoExtctrl_1__await(b).peek;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Eoctrl_1__then {
  int v = 0;
}

extension EoExtctrl_1__then on Eoctrl_1__then {
  int get peek {
    p('fixture.dart:197:11 EoExtctrl_1__then.peek');
    return v;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:203:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__then();
  b.v = a;
  final r = EoExtctrl_1__then(b).peek;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Eoctrl_1__listen {
  int v = 0;
}

extension EoExtctrl_1__listen on Eoctrl_1__listen {
  int get peek {
    p('fixture.dart:225:11 EoExtctrl_1__listen.peek');
    return v;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:231:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__listen();
  b.v = a;
  final r = EoExtctrl_1__listen(b).peek;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:241:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoctrl_1__listen_async {
  int v = 0;
}

extension EoExtctrl_1__listen_async on Eoctrl_1__listen_async {
  int get peek {
    p('fixture.dart:262:11 EoExtctrl_1__listen_async.peek');
    return v;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:268:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__listen_async();
  b.v = a;
  final r = EoExtctrl_1__listen_async(b).peek;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:278:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoctrl_1__awaitfor {
  int v = 0;
}

extension EoExtctrl_1__awaitfor on Eoctrl_1__awaitfor {
  int get peek {
    p('fixture.dart:299:11 EoExtctrl_1__awaitfor.peek');
    return v;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:305:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__awaitfor();
    b.v = a;
    final r = EoExtctrl_1__awaitfor(b).peek;
    sink(r);
  }
}

class Eoflow_extension_override_getter_string__await {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__await on Eoflow_extension_override_getter_string__await {
  String get peek {
    p('fixture.dart:324:14 EoExtflow_extension_override_getter_string__await.peek');
    return v;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:330:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__await();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__await(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__await() async {
  p('fixture.dart:340:14 flow_extension_override_getter_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Eoflow_extension_override_getter_string__then {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__then on Eoflow_extension_override_getter_string__then {
  String get peek {
    p('fixture.dart:351:14 EoExtflow_extension_override_getter_string__then.peek');
    return v;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:357:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__then();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__then(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__then() async {
  p('fixture.dart:367:14 flow_extension_override_getter_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Eoflow_extension_override_getter_string__listen {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__listen on Eoflow_extension_override_getter_string__listen {
  String get peek {
    p('fixture.dart:379:14 EoExtflow_extension_override_getter_string__listen.peek');
    return v;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__listen();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__listen(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__listen() async {
  p('fixture.dart:395:14 flow_extension_override_getter_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:400:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoflow_extension_override_getter_string__listen_async {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__listen_async on Eoflow_extension_override_getter_string__listen_async {
  String get peek {
    p('fixture.dart:416:14 EoExtflow_extension_override_getter_string__listen_async.peek');
    return v;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:422:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__listen_async();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__listen_async(b).peek;
  sinkString(r);
}

Future<void> flow_extension_override_getter_string__listen_async() async {
  p('fixture.dart:432:14 flow_extension_override_getter_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:437:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoflow_extension_override_getter_string__awaitfor {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__awaitfor on Eoflow_extension_override_getter_string__awaitfor {
  String get peek {
    p('fixture.dart:453:14 EoExtflow_extension_override_getter_string__awaitfor.peek');
    return v;
  }
}

Future<void> flow_extension_override_getter_string__awaitfor() async {
  p('fixture.dart:459:14 flow_extension_override_getter_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final b = Eoflow_extension_override_getter_string__awaitfor();
    b.v = a;
    final r = EoExtflow_extension_override_getter_string__awaitfor(b).peek;
    sinkString(r);
  }
}

class Eoctrl_2__await {
  String v = "";
}

extension EoExtctrl_2__await on Eoctrl_2__await {
  String get peek {
    p('fixture.dart:478:14 EoExtctrl_2__await.peek');
    return v;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:484:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__await();
  b.v = a;
  final r = EoExtctrl_2__await(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:494:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Eoctrl_2__then {
  String v = "";
}

extension EoExtctrl_2__then on Eoctrl_2__then {
  String get peek {
    p('fixture.dart:505:14 EoExtctrl_2__then.peek');
    return v;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:511:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__then();
  b.v = a;
  final r = EoExtctrl_2__then(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:521:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Eoctrl_2__listen {
  String v = "";
}

extension EoExtctrl_2__listen on Eoctrl_2__listen {
  String get peek {
    p('fixture.dart:533:14 EoExtctrl_2__listen.peek');
    return v;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:539:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__listen();
  b.v = a;
  final r = EoExtctrl_2__listen(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:549:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:554:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoctrl_2__listen_async {
  String v = "";
}

extension EoExtctrl_2__listen_async on Eoctrl_2__listen_async {
  String get peek {
    p('fixture.dart:570:14 EoExtctrl_2__listen_async.peek');
    return v;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:576:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__listen_async();
  b.v = a;
  final r = EoExtctrl_2__listen_async(b).peek;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:586:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:591:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Eoctrl_2__awaitfor {
  String v = "";
}

extension EoExtctrl_2__awaitfor on Eoctrl_2__awaitfor {
  String get peek {
    p('fixture.dart:607:14 EoExtctrl_2__awaitfor.peek');
    return v;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:613:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final b = Eoctrl_2__awaitfor();
    b.v = a;
    final r = EoExtctrl_2__awaitfor(b).peek;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__await': flow_extension_override_getter__await, 'flow_extension_override_getter__then': flow_extension_override_getter__then, 'flow_extension_override_getter__listen': flow_extension_override_getter__listen, 'flow_extension_override_getter__listen_async': flow_extension_override_getter__listen_async, 'flow_extension_override_getter__awaitfor': flow_extension_override_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extension_override_getter_string__await': flow_extension_override_getter_string__await, 'flow_extension_override_getter_string__then': flow_extension_override_getter_string__then, 'flow_extension_override_getter_string__listen': flow_extension_override_getter_string__listen, 'flow_extension_override_getter_string__listen_async': flow_extension_override_getter_string__listen_async, 'flow_extension_override_getter_string__awaitfor': flow_extension_override_getter_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
