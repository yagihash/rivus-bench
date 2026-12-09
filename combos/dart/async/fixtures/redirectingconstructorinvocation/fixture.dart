import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field__await {
  final int b;

  Rcflow_redirect_arg_field__await(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__await.named(int y) : b = y {
    p('fixture.dart:17:36 Rcflow_redirect_arg_field__await.named');
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:22:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__await(a).b;
  sink(r);
}

Future<void> flow_redirect_arg_field__await() async {
  p('fixture.dart:30:14 flow_redirect_arg_field__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Rcflow_redirect_arg_field__then {
  final int b;

  Rcflow_redirect_arg_field__then(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__then.named(int y) : b = y {
    p('fixture.dart:42:35 Rcflow_redirect_arg_field__then.named');
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:47:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__then(a).b;
  sink(r);
}

Future<void> flow_redirect_arg_field__then() async {
  p('fixture.dart:55:14 flow_redirect_arg_field__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Rcflow_redirect_arg_field__listen {
  final int b;

  Rcflow_redirect_arg_field__listen(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__listen.named(int y) : b = y {
    p('fixture.dart:68:37 Rcflow_redirect_arg_field__listen.named');
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:73:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__listen(a).b;
  sink(r);
}

Future<void> flow_redirect_arg_field__listen() async {
  p('fixture.dart:81:14 flow_redirect_arg_field__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:86:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Rcflow_redirect_arg_field__awaitfor {
  final int b;

  Rcflow_redirect_arg_field__awaitfor(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__awaitfor.named(int y) : b = y {
    p('fixture.dart:103:39 Rcflow_redirect_arg_field__awaitfor.named');
  }
}

Future<void> flow_redirect_arg_field__awaitfor() async {
  p('fixture.dart:108:14 flow_redirect_arg_field__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final r = Rcflow_redirect_arg_field__awaitfor(a).b;
    sink(r);
  }
}

class Rcctrl_1__await {
  final int b;

  Rcctrl_1__await(int v)
      : this.named(v);

  Rcctrl_1__await.named(int y) : b = y {
    p('fixture.dart:126:19 Rcctrl_1__await.named');
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:131:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__await(a).b;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:139:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Rcctrl_1__then {
  final int b;

  Rcctrl_1__then(int v)
      : this.named(v);

  Rcctrl_1__then.named(int y) : b = y {
    p('fixture.dart:151:18 Rcctrl_1__then.named');
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__then(a).b;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:164:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Rcctrl_1__listen {
  final int b;

  Rcctrl_1__listen(int v)
      : this.named(v);

  Rcctrl_1__listen.named(int y) : b = y {
    p('fixture.dart:177:20 Rcctrl_1__listen.named');
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:182:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__listen(a).b;
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:190:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:195:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Rcctrl_1__awaitfor {
  final int b;

  Rcctrl_1__awaitfor(int v)
      : this.named(v);

  Rcctrl_1__awaitfor.named(int y) : b = y {
    p('fixture.dart:212:22 Rcctrl_1__awaitfor.named');
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:217:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final r = Rcctrl_1__awaitfor(a).b;
    sink(r);
  }
}

class Rcflow_redirect_arg_field_string__await {
  final String b;

  Rcflow_redirect_arg_field_string__await(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__await.named(String y) : b = y {
    p('fixture.dart:235:43 Rcflow_redirect_arg_field_string__await.named');
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:240:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__await(a).b;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__await() async {
  p('fixture.dart:248:14 flow_redirect_arg_field_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Rcflow_redirect_arg_field_string__then {
  final String b;

  Rcflow_redirect_arg_field_string__then(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__then.named(String y) : b = y {
    p('fixture.dart:260:42 Rcflow_redirect_arg_field_string__then.named');
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:265:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__then(a).b;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__then() async {
  p('fixture.dart:273:14 flow_redirect_arg_field_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Rcflow_redirect_arg_field_string__listen {
  final String b;

  Rcflow_redirect_arg_field_string__listen(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__listen.named(String y) : b = y {
    p('fixture.dart:286:44 Rcflow_redirect_arg_field_string__listen.named');
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:291:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__listen(a).b;
  sinkString(r);
}

Future<void> flow_redirect_arg_field_string__listen() async {
  p('fixture.dart:299:14 flow_redirect_arg_field_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:304:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Rcflow_redirect_arg_field_string__awaitfor {
  final String b;

  Rcflow_redirect_arg_field_string__awaitfor(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__awaitfor.named(String y) : b = y {
    p('fixture.dart:321:46 Rcflow_redirect_arg_field_string__awaitfor.named');
  }
}

Future<void> flow_redirect_arg_field_string__awaitfor() async {
  p('fixture.dart:326:14 flow_redirect_arg_field_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final r = Rcflow_redirect_arg_field_string__awaitfor(a).b;
    sinkString(r);
  }
}

class Rcctrl_2__await {
  final String b;

  Rcctrl_2__await(String v)
      : this.named(v);

  Rcctrl_2__await.named(String y) : b = y {
    p('fixture.dart:344:19 Rcctrl_2__await.named');
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:349:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__await(a).b;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:357:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Rcctrl_2__then {
  final String b;

  Rcctrl_2__then(String v)
      : this.named(v);

  Rcctrl_2__then.named(String y) : b = y {
    p('fixture.dart:369:18 Rcctrl_2__then.named');
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:374:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__then(a).b;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:382:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Rcctrl_2__listen {
  final String b;

  Rcctrl_2__listen(String v)
      : this.named(v);

  Rcctrl_2__listen.named(String y) : b = y {
    p('fixture.dart:395:20 Rcctrl_2__listen.named');
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:400:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__listen(a).b;
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:408:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:413:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

class Rcctrl_2__awaitfor {
  final String b;

  Rcctrl_2__awaitfor(String v)
      : this.named(v);

  Rcctrl_2__awaitfor.named(String y) : b = y {
    p('fixture.dart:430:22 Rcctrl_2__awaitfor.named');
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:435:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final r = Rcctrl_2__awaitfor(a).b;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field__await': flow_redirect_arg_field__await, 'flow_redirect_arg_field__then': flow_redirect_arg_field__then, 'flow_redirect_arg_field__listen': flow_redirect_arg_field__listen, 'flow_redirect_arg_field__awaitfor': flow_redirect_arg_field__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_redirect_arg_field_string__await': flow_redirect_arg_field_string__await, 'flow_redirect_arg_field_string__then': flow_redirect_arg_field_string__then, 'flow_redirect_arg_field_string__listen': flow_redirect_arg_field_string__listen, 'flow_redirect_arg_field_string__awaitfor': flow_redirect_arg_field_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
