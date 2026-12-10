import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__await() async {
  p('fixture.dart:18:14 flow_list_earlier_declarator__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:24:14 ctxThenE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__then() async {
  p('fixture.dart:31:14 flow_list_earlier_declarator__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:38:14 ctxListenE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__listen() async {
  p('fixture.dart:45:14 flow_list_earlier_declarator__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:50:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:61:14 ctxListenAE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

Future<void> flow_list_earlier_declarator__listen_async() async {
  p('fixture.dart:68:14 flow_list_earlier_declarator__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:73:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_list_earlier_declarator__awaitfor() async {
  p('fixture.dart:84:14 flow_list_earlier_declarator__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    var x = ctxSrc, y = x + 20;
    sink(y);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:95:14 ctxAwaitC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:102:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxThenC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:115:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:122:14 ctxListenC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:129:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:134:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:145:14 ctxListenAC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:152:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:157:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:168:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    var x = 10, y = x + 20;
    sink(y);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:179:14 ctxAwaitSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__await() async {
  p('fixture.dart:186:14 flow_list_earlier_declarator_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:192:14 ctxThenSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__then() async {
  p('fixture.dart:199:14 flow_list_earlier_declarator_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:206:14 ctxListenSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__listen() async {
  p('fixture.dart:213:14 flow_list_earlier_declarator_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:218:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:229:14 ctxListenASE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

Future<void> flow_list_earlier_declarator_string__listen_async() async {
  p('fixture.dart:236:14 flow_list_earlier_declarator_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:241:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_list_earlier_declarator_string__awaitfor() async {
  p('fixture.dart:252:14 flow_list_earlier_declarator_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    var x = ctxSrc, y = x + "c20";
    sinkString(y);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:263:14 ctxAwaitSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:270:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxThenSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:283:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxListenSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:297:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:302:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:313:14 ctxListenASC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:320:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:325:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:336:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    var x = "c10", y = x + "c20";
    sinkString(y);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_earlier_declarator__await': flow_list_earlier_declarator__await, 'flow_list_earlier_declarator__then': flow_list_earlier_declarator__then, 'flow_list_earlier_declarator__listen': flow_list_earlier_declarator__listen, 'flow_list_earlier_declarator__listen_async': flow_list_earlier_declarator__listen_async, 'flow_list_earlier_declarator__awaitfor': flow_list_earlier_declarator__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_list_earlier_declarator_string__await': flow_list_earlier_declarator_string__await, 'flow_list_earlier_declarator_string__then': flow_list_earlier_declarator_string__then, 'flow_list_earlier_declarator_string__listen': flow_list_earlier_declarator_string__listen, 'flow_list_earlier_declarator_string__listen_async': flow_list_earlier_declarator_string__listen_async, 'flow_list_earlier_declarator_string__awaitfor': flow_list_earlier_declarator_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
