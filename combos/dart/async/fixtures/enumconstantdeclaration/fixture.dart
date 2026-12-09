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

enum Lvflow_enum_method_arg__awaitfor {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__awaitfor(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:117:7 Lvflow_enum_method_arg__awaitfor.bump');
    return rank + by;
  }
}

Future<void> flow_enum_method_arg__awaitfor() async {
  p('fixture.dart:123:14 flow_enum_method_arg__awaitfor');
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
    p('fixture.dart:144:7 Lvctrl_1__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__await.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:159:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

enum Lvctrl_1__then {
  low(0),
  high(-5);

  const Lvctrl_1__then(this.rank);

  final int rank;

  int bump(int by) {
    p('fixture.dart:173:7 Lvctrl_1__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:179:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__then.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:188:14 ctrl_1__then');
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
    p('fixture.dart:203:7 Lvctrl_1__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__listen.low;
  final r = l.bump(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:218:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:223:68 func-lit');
    ctxPending = ctxListenC(ctxV);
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
    p('fixture.dart:242:7 Lvctrl_1__awaitfor.bump');
    return rank + by;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:248:14 ctrl_1__awaitfor');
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
    p('fixture.dart:269:10 Lvflow_enum_method_arg_string__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__await.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__await() async {
  p('fixture.dart:284:14 flow_enum_method_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

enum Lvflow_enum_method_arg_string__then {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__then(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:298:10 Lvflow_enum_method_arg_string__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:304:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__then.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__then() async {
  p('fixture.dart:313:14 flow_enum_method_arg_string__then');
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
    p('fixture.dart:328:10 Lvflow_enum_method_arg_string__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:334:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__listen.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> flow_enum_method_arg_string__listen() async {
  p('fixture.dart:343:14 flow_enum_method_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:348:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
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
    p('fixture.dart:367:10 Lvflow_enum_method_arg_string__awaitfor.bump');
    return rank + by;
  }
}

Future<void> flow_enum_method_arg_string__awaitfor() async {
  p('fixture.dart:373:14 flow_enum_method_arg_string__awaitfor');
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
    p('fixture.dart:394:10 Lvctrl_2__await.bump');
    return rank + by;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:400:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__await.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:409:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

enum Lvctrl_2__then {
  low(""),
  high("mark");

  const Lvctrl_2__then(this.rank);

  final String rank;

  String bump(String by) {
    p('fixture.dart:423:10 Lvctrl_2__then.bump');
    return rank + by;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:429:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__then.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:438:14 ctrl_2__then');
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
    p('fixture.dart:453:10 Lvctrl_2__listen.bump');
    return rank + by;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:459:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__listen.low;
  final r = l.bump(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:468:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:473:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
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
    p('fixture.dart:492:10 Lvctrl_2__awaitfor.bump');
    return rank + by;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:498:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_enum_method_arg__await': flow_enum_method_arg__await, 'flow_enum_method_arg__then': flow_enum_method_arg__then, 'flow_enum_method_arg__listen': flow_enum_method_arg__listen, 'flow_enum_method_arg__awaitfor': flow_enum_method_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_enum_method_arg_string__await': flow_enum_method_arg_string__await, 'flow_enum_method_arg_string__then': flow_enum_method_arg_string__then, 'flow_enum_method_arg_string__listen': flow_enum_method_arg_string__listen, 'flow_enum_method_arg_string__awaitfor': flow_enum_method_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
