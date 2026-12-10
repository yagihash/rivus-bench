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

class Tagflow_to_string__listen_async {
  final int n;
  Tagflow_to_string__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:107:10 Tagflow_to_string__listen_async.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:113:14 ctxListenAI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> flow_to_string__listen_async() async {
  p('fixture.dart:124:14 flow_to_string__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:129:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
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
    p('fixture.dart:144:10 Tagflow_to_string__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> flow_to_string__awaitfor() async {
  p('fixture.dart:150:14 flow_to_string__awaitfor');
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
    p('fixture.dart:169:10 Tagctrl_1__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:175:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:186:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Tagctrl_1__then {
  final int n;
  Tagctrl_1__then(this.n);
  @override
  String toString() {
    p('fixture.dart:196:10 Tagctrl_1__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:202:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:213:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Tagctrl_1__listen {
  final int n;
  Tagctrl_1__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:224:10 Tagctrl_1__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:230:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:241:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:246:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagctrl_1__listen_async {
  final int n;
  Tagctrl_1__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:261:10 Tagctrl_1__listen_async.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:267:14 ctxListenAC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:278:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:283:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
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
    p('fixture.dart:298:10 Tagctrl_1__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:304:14 ctrl_1__awaitfor');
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
    p('fixture.dart:323:10 Tagflow_to_string_string__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitSI(String ctxSrc) async {
  p('fixture.dart:329:14 ctxAwaitSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__await() async {
  p('fixture.dart:340:14 flow_to_string_string__await');
  final ctxS = sourceString();
  await ctxAwaitSI(ctxS);
}

class Tagflow_to_string_string__then {
  final String n;
  Tagflow_to_string_string__then(this.n);
  @override
  String toString() {
    p('fixture.dart:350:10 Tagflow_to_string_string__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenSI(String ctxSrc) async {
  p('fixture.dart:356:14 ctxThenSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__then() async {
  p('fixture.dart:367:14 flow_to_string_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSI);
}

class Tagflow_to_string_string__listen {
  final String n;
  Tagflow_to_string_string__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:378:10 Tagflow_to_string_string__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenSI(String ctxSrc) async {
  p('fixture.dart:384:14 ctxListenSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__listen() async {
  p('fixture.dart:395:14 flow_to_string_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:400:74 func-lit');
    ctxPending = ctxListenSI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagflow_to_string_string__listen_async {
  final String n;
  Tagflow_to_string_string__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:415:10 Tagflow_to_string_string__listen_async.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenASI(String ctxSrc) async {
  p('fixture.dart:421:14 ctxListenASI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> flow_to_string_string__listen_async() async {
  p('fixture.dart:432:14 flow_to_string_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:437:74 func-lit');
    ctxPending = ctxListenASI(ctxV);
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
    p('fixture.dart:452:10 Tagflow_to_string_string__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> flow_to_string_string__awaitfor() async {
  p('fixture.dart:458:14 flow_to_string_string__awaitfor');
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
    p('fixture.dart:477:10 Tagctrl_2__await.toString');
    return 'tag$n';
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:483:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__await(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:494:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Tagctrl_2__then {
  final String n;
  Tagctrl_2__then(this.n);
  @override
  String toString() {
    p('fixture.dart:504:10 Tagctrl_2__then.toString');
    return 'tag$n';
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:510:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__then(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:521:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Tagctrl_2__listen {
  final String n;
  Tagctrl_2__listen(this.n);
  @override
  String toString() {
    p('fixture.dart:532:10 Tagctrl_2__listen.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:538:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__listen(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:549:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:554:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Tagctrl_2__listen_async {
  final String n;
  Tagctrl_2__listen_async(this.n);
  @override
  String toString() {
    p('fixture.dart:569:10 Tagctrl_2__listen_async.toString');
    return 'tag$n';
  }
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:575:14 ctxListenASC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__listen_async(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:586:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:591:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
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
    p('fixture.dart:606:10 Tagctrl_2__awaitfor.toString');
    return 'tag$n';
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:612:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_to_string__await': flow_to_string__await, 'flow_to_string__then': flow_to_string__then, 'flow_to_string__listen': flow_to_string__listen, 'flow_to_string__listen_async': flow_to_string__listen_async, 'flow_to_string__awaitfor': flow_to_string__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_to_string_string__await': flow_to_string_string__await, 'flow_to_string_string__then': flow_to_string_string__then, 'flow_to_string_string__listen': flow_to_string_string__listen, 'flow_to_string_string__listen_async': flow_to_string_string__listen_async, 'flow_to_string_string__awaitfor': flow_to_string_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
