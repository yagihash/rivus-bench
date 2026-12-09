import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter__await {
  final int a;
  final int b;
  const Kflow_const_arg_getter__await(this.a) : b = 0;

  int get sum {
    p('fixture.dart:16:11 Kflow_const_arg_getter__await.sum');
    return a + b;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__await(a).sum;
  sink(r);
}

Future<void> flow_const_arg_getter__await() async {
  p('fixture.dart:30:14 flow_const_arg_getter__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Kflow_const_arg_getter__then {
  final int a;
  final int b;
  const Kflow_const_arg_getter__then(this.a) : b = 0;

  int get sum {
    p('fixture.dart:41:11 Kflow_const_arg_getter__then.sum');
    return a + b;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__then(a).sum;
  sink(r);
}

Future<void> flow_const_arg_getter__then() async {
  p('fixture.dart:55:14 flow_const_arg_getter__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Kflow_const_arg_getter__listen {
  final int a;
  final int b;
  const Kflow_const_arg_getter__listen(this.a) : b = 0;

  int get sum {
    p('fixture.dart:67:11 Kflow_const_arg_getter__listen.sum');
    return a + b;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Kflow_const_arg_getter__listen(a).sum;
  sink(r);
}

Future<void> flow_const_arg_getter__listen() async {
  p('fixture.dart:81:14 flow_const_arg_getter__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Kflow_const_arg_getter__awaitfor {
  final int a;
  final int b;
  const Kflow_const_arg_getter__awaitfor(this.a) : b = 0;

  int get sum {
    p('fixture.dart:97:11 Kflow_const_arg_getter__awaitfor.sum');
    return a + b;
  }
}

Future<void> flow_const_arg_getter__awaitfor() async {
  p('fixture.dart:103:14 flow_const_arg_getter__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Kflow_const_arg_getter__awaitfor(a).sum;
    sink(r);
  }
}

class Kctrl_1__await {
  final int a;
  final int b;
  const Kctrl_1__await(this.a) : b = 0;

  int get sum {
    p('fixture.dart:120:11 Kctrl_1__await.sum');
    return a + b;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:126:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__await(a).sum;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Kctrl_1__then {
  final int a;
  final int b;
  const Kctrl_1__then(this.a) : b = 0;

  int get sum {
    p('fixture.dart:145:11 Kctrl_1__then.sum');
    return a + b;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:151:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__then(a).sum;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:159:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Kctrl_1__listen {
  final int a;
  final int b;
  const Kctrl_1__listen(this.a) : b = 0;

  int get sum {
    p('fixture.dart:171:11 Kctrl_1__listen.sum');
    return a + b;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:177:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Kctrl_1__listen(a).sum;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:185:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Kctrl_1__awaitfor {
  final int a;
  final int b;
  const Kctrl_1__awaitfor(this.a) : b = 0;

  int get sum {
    p('fixture.dart:201:11 Kctrl_1__awaitfor.sum');
    return a + b;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:207:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Kctrl_1__awaitfor(a).sum;
    sink(r);
  }
}

class Kflow_const_arg_getter_string__await {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__await(this.a) : b = "";

  String get sum {
    p('fixture.dart:224:14 Kflow_const_arg_getter_string__await.sum');
    return a + b;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:230:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__await(a).sum;
  sinkString(r);
}

Future<void> flow_const_arg_getter_string__await() async {
  p('fixture.dart:238:14 flow_const_arg_getter_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Kflow_const_arg_getter_string__then {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__then(this.a) : b = "";

  String get sum {
    p('fixture.dart:249:14 Kflow_const_arg_getter_string__then.sum');
    return a + b;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:255:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__then(a).sum;
  sinkString(r);
}

Future<void> flow_const_arg_getter_string__then() async {
  p('fixture.dart:263:14 flow_const_arg_getter_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Kflow_const_arg_getter_string__listen {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__listen(this.a) : b = "";

  String get sum {
    p('fixture.dart:275:14 Kflow_const_arg_getter_string__listen.sum');
    return a + b;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:281:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Kflow_const_arg_getter_string__listen(a).sum;
  sinkString(r);
}

Future<void> flow_const_arg_getter_string__listen() async {
  p('fixture.dart:289:14 flow_const_arg_getter_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Kflow_const_arg_getter_string__awaitfor {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string__awaitfor(this.a) : b = "";

  String get sum {
    p('fixture.dart:305:14 Kflow_const_arg_getter_string__awaitfor.sum');
    return a + b;
  }
}

Future<void> flow_const_arg_getter_string__awaitfor() async {
  p('fixture.dart:311:14 flow_const_arg_getter_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Kflow_const_arg_getter_string__awaitfor(a).sum;
    sinkString(r);
  }
}

class Kctrl_2__await {
  final String a;
  final String b;
  const Kctrl_2__await(this.a) : b = "";

  String get sum {
    p('fixture.dart:328:14 Kctrl_2__await.sum');
    return a + b;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:334:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__await(a).sum;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:342:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Kctrl_2__then {
  final String a;
  final String b;
  const Kctrl_2__then(this.a) : b = "";

  String get sum {
    p('fixture.dart:353:14 Kctrl_2__then.sum');
    return a + b;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:359:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__then(a).sum;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:367:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Kctrl_2__listen {
  final String a;
  final String b;
  const Kctrl_2__listen(this.a) : b = "";

  String get sum {
    p('fixture.dart:379:14 Kctrl_2__listen.sum');
    return a + b;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:385:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Kctrl_2__listen(a).sum;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:393:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Kctrl_2__awaitfor {
  final String a;
  final String b;
  const Kctrl_2__awaitfor(this.a) : b = "";

  String get sum {
    p('fixture.dart:409:14 Kctrl_2__awaitfor.sum');
    return a + b;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:415:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Kctrl_2__awaitfor(a).sum;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter__await': flow_const_arg_getter__await, 'flow_const_arg_getter__then': flow_const_arg_getter__then, 'flow_const_arg_getter__listen': flow_const_arg_getter__listen, 'flow_const_arg_getter__awaitfor': flow_const_arg_getter__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_const_arg_getter_string__await': flow_const_arg_getter_string__await, 'flow_const_arg_getter_string__then': flow_const_arg_getter_string__then, 'flow_const_arg_getter_string__listen': flow_const_arg_getter_string__listen, 'flow_const_arg_getter_string__awaitfor': flow_const_arg_getter_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
