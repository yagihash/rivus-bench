import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_a__await() async {
  p('fixture.dart:24:14 flow_guard_a__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_a__then() async {
  p('fixture.dart:43:14 flow_guard_a__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_a__listen() async {
  p('fixture.dart:63:14 flow_guard_a__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_a__awaitfor() async {
  p('fixture.dart:74:14 flow_guard_a__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:91:14 ctxAwaitI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_scrutinee__await() async {
  p('fixture.dart:104:14 flow_guard_scrutinee__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:110:14 ctxThenI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_scrutinee__then() async {
  p('fixture.dart:123:14 flow_guard_scrutinee__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:130:14 ctxListenI');
  final w = ctxSrc;
  final s = d() ? w : (d() ? -w : 0);
  final u = 50;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> flow_guard_scrutinee__listen() async {
  p('fixture.dart:143:14 flow_guard_scrutinee__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_scrutinee__awaitfor() async {
  p('fixture.dart:154:14 flow_guard_scrutinee__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final w = ctxSrc;
    final s = d() ? w : (d() ? -w : 0);
    final u = 50;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:171:14 ctxAwaitC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:184:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:190:14 ctxThenC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:203:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:210:14 ctxListenC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => 10,
    int n when n >= 5 => 20,
    _ => 30,
  };
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:223:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:234:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => 10,
      int n when n >= 5 => 20,
      _ => 30,
    };
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:251:14 ctxAwaitSE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> flow_guard_a_string__await() async {
  p('fixture.dart:264:14 flow_guard_a_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:270:14 ctxThenSE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> flow_guard_a_string__then() async {
  p('fixture.dart:283:14 flow_guard_a_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:290:14 ctxListenSE');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = "c50";
  final x = switch (s) {
    int n when n < 0 => ctxSrc,
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> flow_guard_a_string__listen() async {
  p('fixture.dart:303:14 flow_guard_a_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_a_string__awaitfor() async {
  p('fixture.dart:314:14 flow_guard_a_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = "c50";
    final x = switch (s) {
      int n when n < 0 => ctxSrc,
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:331:14 ctxAwaitSC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:344:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:350:14 ctxThenSC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:363:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:370:14 ctxListenSC');
  final w = 40;
  final s = d() ? w : (d() ? -w : 0);
  final u = ctxSrc;
  final x = switch (s) {
    int n when n < 0 => "c10",
    int n when n >= 5 => "c20",
    _ => "c30",
  };
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:383:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:394:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final w = 40;
    final s = d() ? w : (d() ? -w : 0);
    final u = ctxSrc;
    final x = switch (s) {
      int n when n < 0 => "c10",
      int n when n >= 5 => "c20",
      _ => "c30",
    };
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_a__await': flow_guard_a__await, 'flow_guard_a__then': flow_guard_a__then, 'flow_guard_a__listen': flow_guard_a__listen, 'flow_guard_a__awaitfor': flow_guard_a__awaitfor, 'flow_guard_scrutinee__await': flow_guard_scrutinee__await, 'flow_guard_scrutinee__then': flow_guard_scrutinee__then, 'flow_guard_scrutinee__listen': flow_guard_scrutinee__listen, 'flow_guard_scrutinee__awaitfor': flow_guard_scrutinee__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_guard_a_string__await': flow_guard_a_string__await, 'flow_guard_a_string__then': flow_guard_a_string__then, 'flow_guard_a_string__listen': flow_guard_a_string__listen, 'flow_guard_a_string__awaitfor': flow_guard_a_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
