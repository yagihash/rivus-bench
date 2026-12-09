import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__await() async {
  p('fixture.dart:23:14 flow_guarded_bind__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__then() async {
  p('fixture.dart:41:14 flow_guarded_bind__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__listen() async {
  p('fixture.dart:60:14 flow_guarded_bind__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guarded_bind__awaitfor() async {
  p('fixture.dart:71:14 flow_guarded_bind__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:87:14 ctxAwaitC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:99:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:105:14 ctxThenC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:117:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxListenC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:136:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:147:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:163:14 ctxAwaitSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__await() async {
  p('fixture.dart:175:14 flow_guarded_bind_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:181:14 ctxThenSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__then() async {
  p('fixture.dart:193:14 flow_guarded_bind_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:200:14 ctxListenSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__listen() async {
  p('fixture.dart:212:14 flow_guarded_bind_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_guarded_bind_string__awaitfor() async {
  p('fixture.dart:223:14 flow_guarded_bind_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String o = ctxSrc;
    final u = "c20";
    switch (o) {
      case var x when d():
        sinkString(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:239:14 ctxAwaitSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:251:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:257:14 ctxThenSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:269:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:276:14 ctxListenSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:288:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:299:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String o = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sinkString(x);
      default:
        break;
    }
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__await': flow_guarded_bind__await, 'flow_guarded_bind__then': flow_guarded_bind__then, 'flow_guarded_bind__listen': flow_guarded_bind__listen, 'flow_guarded_bind__awaitfor': flow_guarded_bind__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_guarded_bind_string__await': flow_guarded_bind_string__await, 'flow_guarded_bind_string__then': flow_guarded_bind_string__then, 'flow_guarded_bind_string__listen': flow_guarded_bind_string__listen, 'flow_guarded_bind_string__awaitfor': flow_guarded_bind_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
