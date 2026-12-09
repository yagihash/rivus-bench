import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Shapeflow_factory_arg_field__await {
  final int n;
  Shapeflow_factory_arg_field__await._(this.n);

  factory Shapeflow_factory_arg_field__await(int n) {
    p('fixture.dart:15:11 Shapeflow_factory_arg_field__await');
    return Shapeflow_factory_arg_field__await._(n);
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__await(a).n;
  sink(r);
}

Future<void> flow_factory_arg_field__await() async {
  p('fixture.dart:29:14 flow_factory_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Shapeflow_factory_arg_field__then {
  final int n;
  Shapeflow_factory_arg_field__then._(this.n);

  factory Shapeflow_factory_arg_field__then(int n) {
    p('fixture.dart:39:11 Shapeflow_factory_arg_field__then');
    return Shapeflow_factory_arg_field__then._(n);
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__then(a).n;
  sink(r);
}

Future<void> flow_factory_arg_field__then() async {
  p('fixture.dart:53:14 flow_factory_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Shapeflow_factory_arg_field__listen {
  final int n;
  Shapeflow_factory_arg_field__listen._(this.n);

  factory Shapeflow_factory_arg_field__listen(int n) {
    p('fixture.dart:64:11 Shapeflow_factory_arg_field__listen');
    return Shapeflow_factory_arg_field__listen._(n);
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:70:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Shapeflow_factory_arg_field__listen(a).n;
  sink(r);
}

Future<void> flow_factory_arg_field__listen() async {
  p('fixture.dart:78:14 flow_factory_arg_field__listen');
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

class Shapeflow_factory_arg_field__awaitfor {
  final int n;
  Shapeflow_factory_arg_field__awaitfor._(this.n);

  factory Shapeflow_factory_arg_field__awaitfor(int n) {
    p('fixture.dart:98:11 Shapeflow_factory_arg_field__awaitfor');
    return Shapeflow_factory_arg_field__awaitfor._(n);
  }
}

Future<void> flow_factory_arg_field__awaitfor() async {
  p('fixture.dart:104:14 flow_factory_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Shapeflow_factory_arg_field__awaitfor(a).n;
    sink(r);
  }
}

class Shapectrl_1__await {
  final int n;
  Shapectrl_1__await._(this.n);

  factory Shapectrl_1__await(int n) {
    p('fixture.dart:120:11 Shapectrl_1__await');
    return Shapectrl_1__await._(n);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__await(a).n;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Shapectrl_1__then {
  final int n;
  Shapectrl_1__then._(this.n);

  factory Shapectrl_1__then(int n) {
    p('fixture.dart:144:11 Shapectrl_1__then');
    return Shapectrl_1__then._(n);
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__then(a).n;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:158:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Shapectrl_1__listen {
  final int n;
  Shapectrl_1__listen._(this.n);

  factory Shapectrl_1__listen(int n) {
    p('fixture.dart:169:11 Shapectrl_1__listen');
    return Shapectrl_1__listen._(n);
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:175:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Shapectrl_1__listen(a).n;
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

class Shapectrl_1__awaitfor {
  final int n;
  Shapectrl_1__awaitfor._(this.n);

  factory Shapectrl_1__awaitfor(int n) {
    p('fixture.dart:203:11 Shapectrl_1__awaitfor');
    return Shapectrl_1__awaitfor._(n);
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:209:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Shapectrl_1__awaitfor(a).n;
    sink(r);
  }
}

class Shapeflow_factory_arg_field_string__await {
  final String n;
  Shapeflow_factory_arg_field_string__await._(this.n);

  factory Shapeflow_factory_arg_field_string__await(String n) {
    p('fixture.dart:225:11 Shapeflow_factory_arg_field_string__await');
    return Shapeflow_factory_arg_field_string__await._(n);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:231:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__await(a).n;
  sinkString(r);
}

Future<void> flow_factory_arg_field_string__await() async {
  p('fixture.dart:239:14 flow_factory_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Shapeflow_factory_arg_field_string__then {
  final String n;
  Shapeflow_factory_arg_field_string__then._(this.n);

  factory Shapeflow_factory_arg_field_string__then(String n) {
    p('fixture.dart:249:11 Shapeflow_factory_arg_field_string__then');
    return Shapeflow_factory_arg_field_string__then._(n);
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__then(a).n;
  sinkString(r);
}

Future<void> flow_factory_arg_field_string__then() async {
  p('fixture.dart:263:14 flow_factory_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Shapeflow_factory_arg_field_string__listen {
  final String n;
  Shapeflow_factory_arg_field_string__listen._(this.n);

  factory Shapeflow_factory_arg_field_string__listen(String n) {
    p('fixture.dart:274:11 Shapeflow_factory_arg_field_string__listen');
    return Shapeflow_factory_arg_field_string__listen._(n);
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:280:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string__listen(a).n;
  sinkString(r);
}

Future<void> flow_factory_arg_field_string__listen() async {
  p('fixture.dart:288:14 flow_factory_arg_field_string__listen');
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

class Shapeflow_factory_arg_field_string__awaitfor {
  final String n;
  Shapeflow_factory_arg_field_string__awaitfor._(this.n);

  factory Shapeflow_factory_arg_field_string__awaitfor(String n) {
    p('fixture.dart:308:11 Shapeflow_factory_arg_field_string__awaitfor');
    return Shapeflow_factory_arg_field_string__awaitfor._(n);
  }
}

Future<void> flow_factory_arg_field_string__awaitfor() async {
  p('fixture.dart:314:14 flow_factory_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Shapeflow_factory_arg_field_string__awaitfor(a).n;
    sinkString(r);
  }
}

class Shapectrl_2__await {
  final String n;
  Shapectrl_2__await._(this.n);

  factory Shapectrl_2__await(String n) {
    p('fixture.dart:330:11 Shapectrl_2__await');
    return Shapectrl_2__await._(n);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:336:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__await(a).n;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:344:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Shapectrl_2__then {
  final String n;
  Shapectrl_2__then._(this.n);

  factory Shapectrl_2__then(String n) {
    p('fixture.dart:354:11 Shapectrl_2__then');
    return Shapectrl_2__then._(n);
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:360:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__then(a).n;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:368:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Shapectrl_2__listen {
  final String n;
  Shapectrl_2__listen._(this.n);

  factory Shapectrl_2__listen(String n) {
    p('fixture.dart:379:11 Shapectrl_2__listen');
    return Shapectrl_2__listen._(n);
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Shapectrl_2__listen(a).n;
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

class Shapectrl_2__awaitfor {
  final String n;
  Shapectrl_2__awaitfor._(this.n);

  factory Shapectrl_2__awaitfor(String n) {
    p('fixture.dart:413:11 Shapectrl_2__awaitfor');
    return Shapectrl_2__awaitfor._(n);
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:419:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Shapectrl_2__awaitfor(a).n;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field__await': flow_factory_arg_field__await, 'flow_factory_arg_field__then': flow_factory_arg_field__then, 'flow_factory_arg_field__listen': flow_factory_arg_field__listen, 'flow_factory_arg_field__awaitfor': flow_factory_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_factory_arg_field_string__await': flow_factory_arg_field_string__await, 'flow_factory_arg_field_string__then': flow_factory_arg_field_string__then, 'flow_factory_arg_field_string__listen': flow_factory_arg_field_string__listen, 'flow_factory_arg_field_string__awaitfor': flow_factory_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
