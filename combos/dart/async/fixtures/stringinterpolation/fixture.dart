import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Tagflow_to_string__await {
  final int n;
  Tagflow_to_string__await(this.n);
  @override
  String toString() {
    p('fixture.dart:15:10 Tagflow_to_string__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:21:14 ctxAwaitI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__await() async {
  p('fixture.dart:32:14 flow_to_string__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

class Tagflow_to_string__then {
  final int n;
  Tagflow_to_string__then(this.n);
  @override
  String toString() {
    p('fixture.dart:42:10 Tagflow_to_string__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:48:14 ctxThenI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__then() async {
  p('fixture.dart:59:14 flow_to_string__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

class Tagflow_to_string__listen {
  final int n;
  Tagflow_to_string__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:70:10 Tagflow_to_string__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:76:14 ctxListenI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__listen() async {
  p('fixture.dart:87:14 flow_to_string__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:92:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagflow_to_string__awaitfor {
  final int n;
  Tagflow_to_string__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:107:10 Tagflow_to_string__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> flow_to_string__awaitfor() async {
  p('fixture.dart:113:14 flow_to_string__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final o = Tagflow_to_string__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

class Tagctrl_1__await {
  final int n;
  Tagctrl_1__await(this.n);
  @override
  String toString() {
    p('fixture.dart:132:10 Tagctrl_1__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:138:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:149:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Tagctrl_1__then {
  final int n;
  Tagctrl_1__then(this.n);
  @override
  String toString() {
    p('fixture.dart:159:10 Tagctrl_1__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:165:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:176:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Tagctrl_1__listen {
  final int n;
  Tagctrl_1__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:187:10 Tagctrl_1__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:193:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:204:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:209:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagctrl_1__awaitfor {
  final int n;
  Tagctrl_1__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:224:10 Tagctrl_1__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:230:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final o = Tagctrl_1__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as int;
    sink(r);
  }
}

class Tagflow_to_string_string__await {
  final String n;
  Tagflow_to_string_string__await(this.n);
  @override
  String toString() {
    p('fixture.dart:249:10 Tagflow_to_string_string__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:255:14 ctxAwaitSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__await() async {
  p('fixture.dart:266:14 flow_to_string_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

class Tagflow_to_string_string__then {
  final String n;
  Tagflow_to_string_string__then(this.n);
  @override
  String toString() {
    p('fixture.dart:276:10 Tagflow_to_string_string__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:282:14 ctxThenSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__then() async {
  p('fixture.dart:293:14 flow_to_string_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

class Tagflow_to_string_string__listen {
  final String n;
  Tagflow_to_string_string__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:304:10 Tagflow_to_string_string__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:310:14 ctxListenSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__listen() async {
  p('fixture.dart:321:14 flow_to_string_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:326:74 func-lit');
    ctxPending = ctxListenSI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagflow_to_string_string__awaitfor {
  final String n;
  Tagflow_to_string_string__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:341:10 Tagflow_to_string_string__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> flow_to_string_string__awaitfor() async {
  p('fixture.dart:347:14 flow_to_string_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final o = Tagflow_to_string_string__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

class Tagctrl_2__await {
  final String n;
  Tagctrl_2__await(this.n);
  @override
  String toString() {
    p('fixture.dart:366:10 Tagctrl_2__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:372:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:383:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Tagctrl_2__then {
  final String n;
  Tagctrl_2__then(this.n);
  @override
  String toString() {
    p('fixture.dart:393:10 Tagctrl_2__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:399:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:410:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Tagctrl_2__listen {
  final String n;
  Tagctrl_2__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:421:10 Tagctrl_2__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:427:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:438:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:443:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagctrl_2__awaitfor {
  final String n;
  Tagctrl_2__awaitfor(this.n);
  @override
  String toString() {
    p('fixture.dart:458:10 Tagctrl_2__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:464:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final o = Tagctrl_2__awaitfor(a);
    final s = 'v${o}';
    final q = s.substring(4);
    final r = (int.tryParse(q) ?? q) as String;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__await': flow_to_string__await, 'flow_to_string__then': flow_to_string__then, 'flow_to_string__listen': flow_to_string__listen, 'flow_to_string__awaitfor': flow_to_string__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_to_string_string__await': flow_to_string_string__await, 'flow_to_string_string__then': flow_to_string_string__then, 'flow_to_string_string__listen': flow_to_string_string__listen, 'flow_to_string_string__awaitfor': flow_to_string_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
