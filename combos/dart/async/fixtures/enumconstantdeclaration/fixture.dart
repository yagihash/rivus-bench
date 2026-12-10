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

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__await.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__await() async {
  p('fixture.dart:34:14 flow_enum_method_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

enum Lvflow_enum_method_arg__then {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__then(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:48:7 Lvflow_enum_method_arg__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__then.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__then() async {
  p('fixture.dart:63:14 flow_enum_method_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

enum Lvflow_enum_method_arg__listen {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__listen(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:78:7 Lvflow_enum_method_arg__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__listen.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__listen() async {
  p('fixture.dart:93:14 flow_enum_method_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:98:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvflow_enum_method_arg__listen_async {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__listen_async(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:117:7 Lvflow_enum_method_arg__listen_async.bump');
    return rank + by;
  }
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:123:14 ctxListenAE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__listen_async.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> flow_enum_method_arg__listen_async() async {
  p('fixture.dart:132:14 flow_enum_method_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:137:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvflow_enum_method_arg__awaitfor {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__awaitfor(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:156:7 Lvflow_enum_method_arg__awaitfor.bump');
    return rank + by;
  }
}

Future<void> flow_enum_method_arg__awaitfor() async {
  p('fixture.dart:162:14 flow_enum_method_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final l = Lvflow_enum_method_arg__awaitfor.low;
    final r = l.bump(a);
    sink(r);
  }
}

enum Lvctrl_1__await {
  low(0),
  high(-5);

  const Lvctrl_1__await(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:183:7 Lvctrl_1__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:189:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__await.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:198:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

enum Lvctrl_1__then {
  low(0),
  high(-5);

  const Lvctrl_1__then(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:212:7 Lvctrl_1__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:218:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__then.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:227:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

enum Lvctrl_1__listen {
  low(0),
  high(-5);

  const Lvctrl_1__listen(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:242:7 Lvctrl_1__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:248:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__listen.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:257:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:262:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvctrl_1__listen_async {
  low(0),
  high(-5);

  const Lvctrl_1__listen_async(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:281:7 Lvctrl_1__listen_async.bump');
    return rank + by;
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:287:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__listen_async.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:296:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:301:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvctrl_1__awaitfor {
  low(0),
  high(-5);

  const Lvctrl_1__awaitfor(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:320:7 Lvctrl_1__awaitfor.bump');
    return rank + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:326:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final l = Lvctrl_1__awaitfor.low;
    final r = l.bump(a);
    sink(r);
  }
}

enum Lvflow_enum_method_arg_string__await {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__await(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:347:10 Lvflow_enum_method_arg_string__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:353:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__await.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__await() async {
  p('fixture.dart:362:14 flow_enum_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

enum Lvflow_enum_method_arg_string__then {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__then(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:376:10 Lvflow_enum_method_arg_string__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:382:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__then.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__then() async {
  p('fixture.dart:391:14 flow_enum_method_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

enum Lvflow_enum_method_arg_string__listen {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__listen(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:406:10 Lvflow_enum_method_arg_string__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:412:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__listen.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__listen() async {
  p('fixture.dart:421:14 flow_enum_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:426:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvflow_enum_method_arg_string__listen_async {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__listen_async(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:445:10 Lvflow_enum_method_arg_string__listen_async.bump');
    return rank + by;
  }
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:451:14 ctxListenASE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__listen_async.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__listen_async() async {
  p('fixture.dart:460:14 flow_enum_method_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:465:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvflow_enum_method_arg_string__awaitfor {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__awaitfor(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:484:10 Lvflow_enum_method_arg_string__awaitfor.bump');
    return rank + by;
  }
}

Future<void> flow_enum_method_arg_string__awaitfor() async {
  p('fixture.dart:490:14 flow_enum_method_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final l = Lvflow_enum_method_arg_string__awaitfor.low;
    final r = l.bump(a);
    sinkString(r);
  }
}

enum Lvctrl_2__await {
  low(""),
  high("mark");

  const Lvctrl_2__await(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:511:10 Lvctrl_2__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:517:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__await.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:526:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

enum Lvctrl_2__then {
  low(""),
  high("mark");

  const Lvctrl_2__then(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:540:10 Lvctrl_2__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:546:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__then.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:555:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

enum Lvctrl_2__listen {
  low(""),
  high("mark");

  const Lvctrl_2__listen(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:570:10 Lvctrl_2__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:576:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__listen.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:585:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:590:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvctrl_2__listen_async {
  low(""),
  high("mark");

  const Lvctrl_2__listen_async(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:609:10 Lvctrl_2__listen_async.bump');
    return rank + by;
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:615:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__listen_async.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:624:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:629:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

enum Lvctrl_2__awaitfor {
  low(""),
  high("mark");

  const Lvctrl_2__awaitfor(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:648:10 Lvctrl_2__awaitfor.bump');
    return rank + by;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:654:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final l = Lvctrl_2__awaitfor.low;
    final r = l.bump(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__await': flow_enum_method_arg__await, 'flow_enum_method_arg__then': flow_enum_method_arg__then, 'flow_enum_method_arg__listen': flow_enum_method_arg__listen, 'flow_enum_method_arg__listen_async': flow_enum_method_arg__listen_async, 'flow_enum_method_arg__awaitfor': flow_enum_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_enum_method_arg_string__await': flow_enum_method_arg_string__await, 'flow_enum_method_arg_string__then': flow_enum_method_arg_string__then, 'flow_enum_method_arg_string__listen': flow_enum_method_arg_string__listen, 'flow_enum_method_arg_string__listen_async': flow_enum_method_arg_string__listen_async, 'flow_enum_method_arg_string__awaitfor': flow_enum_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
