import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_first__await() async {
  p('fixture.dart:24:14 flow_foreachid_first__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_first__then() async {
  p('fixture.dart:43:14 flow_foreachid_first__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [ctxSrc, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_first__listen() async {
  p('fixture.dart:63:14 flow_foreachid_first__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:68:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_foreachid_first__awaitfor() async {
  p('fixture.dart:79:14 flow_foreachid_first__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = 40;
    var e = 0;
    for (e in [ctxSrc, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(e);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:96:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_cond__await() async {
  p('fixture.dart:109:14 flow_foreachid_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:115:14 ctxThenI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_cond__then() async {
  p('fixture.dart:128:14 flow_foreachid_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:135:14 ctxListenI');
  final c = ctxSrc;
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> flow_foreachid_cond__listen() async {
  p('fixture.dart:148:14 flow_foreachid_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:153:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_foreachid_cond__awaitfor() async {
  p('fixture.dart:164:14 flow_foreachid_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 40;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(e);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:181:14 ctxAwaitC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:194:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:200:14 ctxThenC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:220:14 ctxListenC');
  final c = 30;
  final u = ctxSrc;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:233:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:249:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = ctxSrc;
    var e = 0;
    for (e in [10, 20]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    sink(e);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxAwaitSE');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in [ctxSrc, "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> flow_foreachid_first_string__await() async {
  p('fixture.dart:279:14 flow_foreachid_first_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:285:14 ctxThenSE');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in [ctxSrc, "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> flow_foreachid_first_string__then() async {
  p('fixture.dart:298:14 flow_foreachid_first_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:305:14 ctxListenSE');
  final c = 30;
  final u = "c40";
  var e = "";
  for (e in [ctxSrc, "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> flow_foreachid_first_string__listen() async {
  p('fixture.dart:318:14 flow_foreachid_first_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:323:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_foreachid_first_string__awaitfor() async {
  p('fixture.dart:334:14 flow_foreachid_first_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = "c40";
    var e = "";
    for (e in [ctxSrc, "c20"]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(e);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:351:14 ctxAwaitSC');
  final c = 30;
  final u = ctxSrc;
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:364:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:370:14 ctxThenSC');
  final c = 30;
  final u = ctxSrc;
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:383:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:390:14 ctxListenSC');
  final c = 30;
  final u = ctxSrc;
  var e = "";
  for (e in ["c10", "c20"]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(e);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:403:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:408:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:419:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 30;
    final u = ctxSrc;
    var e = "";
    for (e in ["c10", "c20"]) {
      if (c >= 0 && d()) {
        break;
      }
    }
    sinkString(e);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachid_first__await': flow_foreachid_first__await, 'flow_foreachid_first__then': flow_foreachid_first__then, 'flow_foreachid_first__listen': flow_foreachid_first__listen, 'flow_foreachid_first__awaitfor': flow_foreachid_first__awaitfor, 'flow_foreachid_cond__await': flow_foreachid_cond__await, 'flow_foreachid_cond__then': flow_foreachid_cond__then, 'flow_foreachid_cond__listen': flow_foreachid_cond__listen, 'flow_foreachid_cond__awaitfor': flow_foreachid_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_foreachid_first_string__await': flow_foreachid_first_string__await, 'flow_foreachid_first_string__then': flow_foreachid_first_string__then, 'flow_foreachid_first_string__listen': flow_foreachid_first_string__listen, 'flow_foreachid_first_string__awaitfor': flow_foreachid_first_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
