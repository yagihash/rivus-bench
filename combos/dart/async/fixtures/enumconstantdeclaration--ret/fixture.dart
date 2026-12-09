import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

enum Lvflow_enum_method_arg__await {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__await(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:19:7 Lvflow_enum_method_arg__await.bump');
    return rank + by;
  }
}

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:13 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__await.low;
  final r = l.bump(a);
  return r;
}

Future<void> flow_enum_method_arg__await() async {
  p('fixture.dart:34:14 flow_enum_method_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

enum Lvflow_enum_method_arg__then {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__then(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:49:7 Lvflow_enum_method_arg__then.bump');
    return rank + by;
  }
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:55:13 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__then.low;
  final r = l.bump(a);
  return r;
}

Future<void> flow_enum_method_arg__then() async {
  p('fixture.dart:64:14 flow_enum_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

enum Lvflow_enum_method_arg__listen {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__listen(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:80:7 Lvflow_enum_method_arg__listen.bump');
    return rank + by;
  }
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:86:13 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__listen.low;
  final r = l.bump(a);
  return r;
}

Future<void> flow_enum_method_arg__listen() async {
  p('fixture.dart:95:14 flow_enum_method_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:100:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Lvflow_enum_method_arg__awaitfor {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__awaitfor(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:120:7 Lvflow_enum_method_arg__awaitfor.bump');
    return rank + by;
  }
}

Future<void> flow_enum_method_arg__awaitfor() async {
  p('fixture.dart:126:14 flow_enum_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__awaitfor.low;
    final r = l.bump(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

enum Lvctrl_1__await {
  low(0),
  high(-5);

  const Lvctrl_1__await(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:149:7 Lvctrl_1__await.bump');
    return rank + by;
  }
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:155:13 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__await.low;
  final r = l.bump(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:164:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

enum Lvctrl_1__then {
  low(0),
  high(-5);

  const Lvctrl_1__then(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:179:7 Lvctrl_1__then.bump');
    return rank + by;
  }
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:185:13 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__then.low;
  final r = l.bump(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:194:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

enum Lvctrl_1__listen {
  low(0),
  high(-5);

  const Lvctrl_1__listen(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:210:7 Lvctrl_1__listen.bump');
    return rank + by;
  }
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:216:13 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__listen.low;
  final r = l.bump(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:225:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:230:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

enum Lvctrl_1__awaitfor {
  low(0),
  high(-5);

  const Lvctrl_1__awaitfor(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:250:7 Lvctrl_1__awaitfor.bump');
    return rank + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:256:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__awaitfor.low;
    final r = l.bump(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__await': flow_enum_method_arg__await, 'flow_enum_method_arg__then': flow_enum_method_arg__then, 'flow_enum_method_arg__listen': flow_enum_method_arg__listen, 'flow_enum_method_arg__awaitfor': flow_enum_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
