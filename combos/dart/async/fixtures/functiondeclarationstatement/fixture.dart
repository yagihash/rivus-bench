import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:16:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> flow_localfn_capture__await() async {
  p('fixture.dart:24:14 flow_localfn_capture__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:30:14 ctxThenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:35:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> flow_localfn_capture__then() async {
  p('fixture.dart:43:14 flow_localfn_capture__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:50:14 ctxListenE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:55:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> flow_localfn_capture__listen() async {
  p('fixture.dart:63:14 flow_localfn_capture__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_localfn_capture__awaitfor() async {
  p('fixture.dart:74:14 flow_localfn_capture__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:82:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:91:14 ctxAwaitC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:96:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:104:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:110:14 ctxThenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:115:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:123:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:130:14 ctxListenC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:135:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:143:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:154:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:162:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:171:14 ctxAwaitSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:176:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> flow_localfn_capture_string__await() async {
  p('fixture.dart:184:14 flow_localfn_capture_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:190:14 ctxThenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:195:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> flow_localfn_capture_string__then() async {
  p('fixture.dart:203:14 flow_localfn_capture_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:210:14 ctxListenSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('fixture.dart:215:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> flow_localfn_capture_string__listen() async {
  p('fixture.dart:223:14 flow_localfn_capture_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_localfn_capture_string__awaitfor() async {
  p('fixture.dart:234:14 flow_localfn_capture_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    String pick(String v) {
      p('fixture.dart:242:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:251:14 ctxAwaitSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:256:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:264:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:270:14 ctxThenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:275:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:283:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:290:14 ctxListenSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('fixture.dart:295:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:303:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:314:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    String pick(String v) {
      p('fixture.dart:322:12 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__await': flow_localfn_capture__await, 'flow_localfn_capture__then': flow_localfn_capture__then, 'flow_localfn_capture__listen': flow_localfn_capture__listen, 'flow_localfn_capture__awaitfor': flow_localfn_capture__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_localfn_capture_string__await': flow_localfn_capture_string__await, 'flow_localfn_capture_string__then': flow_localfn_capture_string__then, 'flow_localfn_capture_string__listen': flow_localfn_capture_string__listen, 'flow_localfn_capture_string__awaitfor': flow_localfn_capture_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
