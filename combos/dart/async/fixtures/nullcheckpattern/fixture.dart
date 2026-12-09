import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_then__await() async {
  p('fixture.dart:22:14 flow_nullchk_then__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:28:14 ctxThenE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_then__then() async {
  p('fixture.dart:39:14 flow_nullchk_then__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:46:14 ctxListenE');
  final int? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_then__listen() async {
  p('fixture.dart:57:14 flow_nullchk_then__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:62:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_nullchk_then__awaitfor() async {
  p('fixture.dart:73:14 flow_nullchk_then__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:88:14 ctxAwaitI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_decide__await() async {
  p('fixture.dart:99:14 flow_nullchk_decide__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:105:14 ctxThenI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_decide__then() async {
  p('fixture.dart:116:14 flow_nullchk_decide__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:123:14 ctxListenI');
  final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> flow_nullchk_decide__listen() async {
  p('fixture.dart:134:14 flow_nullchk_decide__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:139:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_nullchk_decide__awaitfor() async {
  p('fixture.dart:150:14 flow_nullchk_decide__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int? o = (ctxSrc >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = 40;
    if (o case var x?) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:165:14 ctxAwaitC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:176:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:182:14 ctxThenC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:193:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:200:14 ctxListenC');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:211:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:216:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:227:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int? o = (30 >= 0 && d()) ? 20 : null;
    var r = 10;
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:242:14 ctxAwaitSE');
  final String? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_nullchk_then_string__await() async {
  p('fixture.dart:253:14 flow_nullchk_then_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:259:14 ctxThenSE');
  final String? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_nullchk_then_string__then() async {
  p('fixture.dart:270:14 flow_nullchk_then_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:277:14 ctxListenSE');
  final String? o = (30 >= 0 && d()) ? ctxSrc : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> flow_nullchk_then_string__listen() async {
  p('fixture.dart:288:14 flow_nullchk_then_string__listen');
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

Future<void> flow_nullchk_then_string__awaitfor() async {
  p('fixture.dart:304:14 flow_nullchk_then_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String? o = (30 >= 0 && d()) ? ctxSrc : null;
    var r = "c10";
    final u = "c40";
    if (o case var x?) {
      r = x;
    }
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:319:14 ctxAwaitSC');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:330:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:336:14 ctxThenSC');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:347:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:354:14 ctxListenSC');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = ctxSrc;
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:365:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:370:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:381:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String? o = (30 >= 0 && d()) ? "c20" : null;
    var r = "c10";
    final u = ctxSrc;
    if (o case var x?) {
      r = x;
    }
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_nullchk_then__await': flow_nullchk_then__await, 'flow_nullchk_then__then': flow_nullchk_then__then, 'flow_nullchk_then__listen': flow_nullchk_then__listen, 'flow_nullchk_then__awaitfor': flow_nullchk_then__awaitfor, 'flow_nullchk_decide__await': flow_nullchk_decide__await, 'flow_nullchk_decide__then': flow_nullchk_decide__then, 'flow_nullchk_decide__listen': flow_nullchk_decide__listen, 'flow_nullchk_decide__awaitfor': flow_nullchk_decide__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_nullchk_then_string__await': flow_nullchk_then_string__await, 'flow_nullchk_then_string__then': flow_nullchk_then_string__then, 'flow_nullchk_then_string__listen': flow_nullchk_then_string__listen, 'flow_nullchk_then_string__awaitfor': flow_nullchk_then_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
