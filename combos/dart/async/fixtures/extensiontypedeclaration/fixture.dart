import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

extension type Mtflow_extension_type_arg__await(int n) implements int {
  int doubled() {
    p('fixture.dart:12:7 Mtflow_extension_type_arg__await.doubled');
    return n + n;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:18:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__await(a);
  final r = m.doubled();
  sink(r);
}

Future<void> flow_extension_type_arg__await() async {
  p('fixture.dart:27:14 flow_extension_type_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

extension type Mtflow_extension_type_arg__then(int n) implements int {
  int doubled() {
    p('fixture.dart:34:7 Mtflow_extension_type_arg__then.doubled');
    return n + n;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:40:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__then(a);
  final r = m.doubled();
  sink(r);
}

Future<void> flow_extension_type_arg__then() async {
  p('fixture.dart:49:14 flow_extension_type_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

extension type Mtflow_extension_type_arg__listen(int n) implements int {
  int doubled() {
    p('fixture.dart:57:7 Mtflow_extension_type_arg__listen.doubled');
    return n + n;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:63:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__listen(a);
  final r = m.doubled();
  sink(r);
}

Future<void> flow_extension_type_arg__listen() async {
  p('fixture.dart:72:14 flow_extension_type_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

extension type Mtflow_extension_type_arg__awaitfor(int n) implements int {
  int doubled() {
    p('fixture.dart:89:7 Mtflow_extension_type_arg__awaitfor.doubled');
    return n + n;
  }
}

Future<void> flow_extension_type_arg__awaitfor() async {
  p('fixture.dart:95:14 flow_extension_type_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final m = Mtflow_extension_type_arg__awaitfor(a);
    final r = m.doubled();
    sink(r);
  }
}

extension type Mtctrl_1__await(int n) implements int {
  int doubled() {
    p('fixture.dart:109:7 Mtctrl_1__await.doubled');
    return n + n;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:115:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__await(a);
  final r = m.doubled();
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:124:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

extension type Mtctrl_1__then(int n) implements int {
  int doubled() {
    p('fixture.dart:131:7 Mtctrl_1__then.doubled');
    return n + n;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:137:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__then(a);
  final r = m.doubled();
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:146:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

extension type Mtctrl_1__listen(int n) implements int {
  int doubled() {
    p('fixture.dart:154:7 Mtctrl_1__listen.doubled');
    return n + n;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:160:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__listen(a);
  final r = m.doubled();
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:169:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

extension type Mtctrl_1__awaitfor(int n) implements int {
  int doubled() {
    p('fixture.dart:186:7 Mtctrl_1__awaitfor.doubled');
    return n + n;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:192:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final m = Mtctrl_1__awaitfor(a);
    final r = m.doubled();
    sink(r);
  }
}

extension type Mtflow_extension_type_arg_string__await(String n) implements String {
  String doubled() {
    p('fixture.dart:206:10 Mtflow_extension_type_arg_string__await.doubled');
    return n + n;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:212:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__await(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> flow_extension_type_arg_string__await() async {
  p('fixture.dart:221:14 flow_extension_type_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

extension type Mtflow_extension_type_arg_string__then(String n) implements String {
  String doubled() {
    p('fixture.dart:228:10 Mtflow_extension_type_arg_string__then.doubled');
    return n + n;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:234:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__then(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> flow_extension_type_arg_string__then() async {
  p('fixture.dart:243:14 flow_extension_type_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

extension type Mtflow_extension_type_arg_string__listen(String n) implements String {
  String doubled() {
    p('fixture.dart:251:10 Mtflow_extension_type_arg_string__listen.doubled');
    return n + n;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:257:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__listen(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> flow_extension_type_arg_string__listen() async {
  p('fixture.dart:266:14 flow_extension_type_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:271:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

extension type Mtflow_extension_type_arg_string__awaitfor(String n) implements String {
  String doubled() {
    p('fixture.dart:283:10 Mtflow_extension_type_arg_string__awaitfor.doubled');
    return n + n;
  }
}

Future<void> flow_extension_type_arg_string__awaitfor() async {
  p('fixture.dart:289:14 flow_extension_type_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final m = Mtflow_extension_type_arg_string__awaitfor(a);
    final r = m.doubled();
    sinkString(r);
  }
}

extension type Mtctrl_2__await(String n) implements String {
  String doubled() {
    p('fixture.dart:303:10 Mtctrl_2__await.doubled');
    return n + n;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:309:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__await(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:318:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

extension type Mtctrl_2__then(String n) implements String {
  String doubled() {
    p('fixture.dart:325:10 Mtctrl_2__then.doubled');
    return n + n;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:331:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__then(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:340:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

extension type Mtctrl_2__listen(String n) implements String {
  String doubled() {
    p('fixture.dart:348:10 Mtctrl_2__listen.doubled');
    return n + n;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:354:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__listen(a);
  final r = m.doubled();
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:363:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:368:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

extension type Mtctrl_2__awaitfor(String n) implements String {
  String doubled() {
    p('fixture.dart:380:10 Mtctrl_2__awaitfor.doubled');
    return n + n;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:386:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final m = Mtctrl_2__awaitfor(a);
    final r = m.doubled();
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg__await': flow_extension_type_arg__await, 'flow_extension_type_arg__then': flow_extension_type_arg__then, 'flow_extension_type_arg__listen': flow_extension_type_arg__listen, 'flow_extension_type_arg__awaitfor': flow_extension_type_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_extension_type_arg_string__await': flow_extension_type_arg_string__await, 'flow_extension_type_arg_string__then': flow_extension_type_arg_string__then, 'flow_extension_type_arg_string__listen': flow_extension_type_arg_string__listen, 'flow_extension_type_arg_string__awaitfor': flow_extension_type_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
