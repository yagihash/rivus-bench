import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:18:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

Future<void> flow_capture_read__await() async {
  p('fixture.dart:27:14 flow_capture_read__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxThenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:40:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

Future<void> flow_capture_read__then() async {
  p('fixture.dart:49:14 flow_capture_read__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:56:14 ctxListenE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:63:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

Future<void> flow_capture_read__listen() async {
  p('fixture.dart:72:14 flow_capture_read__listen');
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

Future<void> flow_capture_read__awaitfor() async {
  p('fixture.dart:88:14 flow_capture_read__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:98:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:108:14 ctxAwaitC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:115:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:124:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxThenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:137:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:146:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:153:14 ctxListenC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:160:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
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

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:185:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final w = 30;
    var n = 0;
    final f = (int x) {
      p('fixture.dart:195:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sink(r + n);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:205:14 ctxAwaitSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:212:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

Future<void> flow_capture_read_string__await() async {
  p('fixture.dart:221:14 flow_capture_read_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:227:14 ctxThenSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:234:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

Future<void> flow_capture_read_string__then() async {
  p('fixture.dart:243:14 flow_capture_read_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:250:14 ctxListenSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:257:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

Future<void> flow_capture_read_string__listen() async {
  p('fixture.dart:266:14 flow_capture_read_string__listen');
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

Future<void> flow_capture_read_string__awaitfor() async {
  p('fixture.dart:282:14 flow_capture_read_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final w = "c30";
    var n = "";
    final f = (String x) {
      p('fixture.dart:292:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sinkString(r + n);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:302:14 ctxAwaitSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:309:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:318:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:324:14 ctxThenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:331:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:340:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:347:14 ctxListenSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:354:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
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

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:379:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final w = "c30";
    var n = "";
    final f = (String x) {
      p('fixture.dart:389:15 func-lit');
      n = w;
      return x + a;
    };
    final r = f(b);
    sinkString(r + n);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read__await': flow_capture_read__await, 'flow_capture_read__then': flow_capture_read__then, 'flow_capture_read__listen': flow_capture_read__listen, 'flow_capture_read__awaitfor': flow_capture_read__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_capture_read_string__await': flow_capture_read_string__await, 'flow_capture_read_string__then': flow_capture_read_string__then, 'flow_capture_read_string__listen': flow_capture_read_string__listen, 'flow_capture_read_string__awaitfor': flow_capture_read_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
