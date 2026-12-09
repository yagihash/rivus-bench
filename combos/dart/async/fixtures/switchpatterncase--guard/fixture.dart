import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_pass__await() async {
  p('fixture.dart:28:14 flow_guard_pass__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:34:14 ctxThenE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_pass__then() async {
  p('fixture.dart:51:14 flow_guard_pass__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxListenE');
  var x = 0;
  final c = 40;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_pass__listen() async {
  p('fixture.dart:75:14 flow_guard_pass__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_pass__awaitfor() async {
  p('fixture.dart:86:14 flow_guard_pass__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 40;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = ctxSrc;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:107:14 ctxAwaitI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_cond__await() async {
  p('fixture.dart:124:14 flow_guard_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:130:14 ctxThenI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_cond__then() async {
  p('fixture.dart:147:14 flow_guard_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:154:14 ctxListenI');
  var x = 0;
  final c = ctxSrc;
  final u = 50;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> flow_guard_cond__listen() async {
  p('fixture.dart:171:14 flow_guard_cond__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_cond__awaitfor() async {
  p('fixture.dart:182:14 flow_guard_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = ctxSrc;
    final u = 50;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:203:14 ctxAwaitC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:220:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:226:14 ctxThenC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:243:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:250:14 ctxListenC');
  var x = 0;
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = 10;
    case > 1:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:267:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:278:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final c = 40;
    final u = ctxSrc;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = 10;
      case > 1:
        x = 20;
      default:
        x = 30;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:299:14 ctxAwaitSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_guard_pass_string__await() async {
  p('fixture.dart:316:14 flow_guard_pass_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:322:14 ctxThenSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_guard_pass_string__then() async {
  p('fixture.dart:339:14 flow_guard_pass_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:346:14 ctxListenSE');
  var x = "";
  final c = 40;
  final u = "c50";
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = ctxSrc;
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> flow_guard_pass_string__listen() async {
  p('fixture.dart:363:14 flow_guard_pass_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guard_pass_string__awaitfor() async {
  p('fixture.dart:374:14 flow_guard_pass_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 40;
    final u = "c50";
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = ctxSrc;
      case > 1:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:395:14 ctxAwaitSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:412:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:418:14 ctxThenSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:435:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:442:14 ctxListenSC');
  var x = "";
  final c = 40;
  final u = ctxSrc;
  final v = d() ? 7 : 0;
  switch (v) {
    case > 1 when c >= 0 && d():
      x = "c10";
    case > 1:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:459:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:470:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final c = 40;
    final u = ctxSrc;
    final v = d() ? 7 : 0;
    switch (v) {
      case > 1 when c >= 0 && d():
        x = "c10";
      case > 1:
        x = "c20";
      default:
        x = "c30";
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guard_pass__await': flow_guard_pass__await, 'flow_guard_pass__then': flow_guard_pass__then, 'flow_guard_pass__listen': flow_guard_pass__listen, 'flow_guard_pass__awaitfor': flow_guard_pass__awaitfor, 'flow_guard_cond__await': flow_guard_cond__await, 'flow_guard_cond__then': flow_guard_cond__then, 'flow_guard_cond__listen': flow_guard_cond__listen, 'flow_guard_cond__awaitfor': flow_guard_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_guard_pass_string__await': flow_guard_pass_string__await, 'flow_guard_pass_string__then': flow_guard_pass_string__then, 'flow_guard_pass_string__listen': flow_guard_pass_string__listen, 'flow_guard_pass_string__awaitfor': flow_guard_pass_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
