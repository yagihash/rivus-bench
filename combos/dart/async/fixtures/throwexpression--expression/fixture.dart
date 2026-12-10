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
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__await() async {
  p('fixture.dart:24:14 flow_thrown_param__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__then() async {
  p('fixture.dart:43:14 flow_thrown_param__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__listen() async {
  p('fixture.dart:63:14 flow_thrown_param__listen');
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

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:79:14 ctxListenAE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_thrown_param__listen_async() async {
  p('fixture.dart:92:14 flow_thrown_param__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:97:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_thrown_param__awaitfor() async {
  p('fixture.dart:108:14 flow_thrown_param__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:125:14 ctxAwaitC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:138:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:144:14 ctxThenC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:157:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:164:14 ctxListenC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:177:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:182:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:193:14 ctxListenAC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:206:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:211:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:222:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__await() async {
  p('fixture.dart:252:14 flow_thrown_param_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:258:14 ctxThenSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__then() async {
  p('fixture.dart:271:14 flow_thrown_param_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:278:14 ctxListenSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__listen() async {
  p('fixture.dart:291:14 flow_thrown_param_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:296:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:307:14 ctxListenASE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_thrown_param_string__listen_async() async {
  p('fixture.dart:320:14 flow_thrown_param_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:325:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_thrown_param_string__awaitfor() async {
  p('fixture.dart:336:14 flow_thrown_param_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = "c30";
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw ctxSrc);
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:353:14 ctxAwaitSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:366:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:372:14 ctxThenSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:385:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:392:14 ctxListenSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:405:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:410:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:421:14 ctxListenASC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:434:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:439:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:450:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final u = ctxSrc;
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw "c10");
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__await': flow_thrown_param__await, 'flow_thrown_param__then': flow_thrown_param__then, 'flow_thrown_param__listen': flow_thrown_param__listen, 'flow_thrown_param__listen_async': flow_thrown_param__listen_async, 'flow_thrown_param__awaitfor': flow_thrown_param__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_thrown_param_string__await': flow_thrown_param_string__await, 'flow_thrown_param_string__then': flow_thrown_param_string__then, 'flow_thrown_param_string__listen': flow_thrown_param_string__listen, 'flow_thrown_param_string__listen_async': flow_thrown_param_string__listen_async, 'flow_thrown_param_string__awaitfor': flow_thrown_param_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
