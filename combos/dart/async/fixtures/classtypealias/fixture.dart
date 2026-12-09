import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_alias_mixin_super_arg__await.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__await on Bsflow_alias_mixin_super_arg__await {
  int pass(int v) {
    p('fixture.dart:18:7 Mxflow_alias_mixin_super_arg__await.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__await = Bsflow_alias_mixin_super_arg__await with Mxflow_alias_mixin_super_arg__await;

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:25:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__await() async {
  p('fixture.dart:34:14 flow_alias_mixin_super_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:41:7 Bsflow_alias_mixin_super_arg__then.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__then on Bsflow_alias_mixin_super_arg__then {
  int pass(int v) {
    p('fixture.dart:47:7 Mxflow_alias_mixin_super_arg__then.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__then = Bsflow_alias_mixin_super_arg__then with Mxflow_alias_mixin_super_arg__then;

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__then() async {
  p('fixture.dart:63:14 flow_alias_mixin_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:71:7 Bsflow_alias_mixin_super_arg__listen.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__listen on Bsflow_alias_mixin_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:77:7 Mxflow_alias_mixin_super_arg__listen.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__listen = Bsflow_alias_mixin_super_arg__listen with Mxflow_alias_mixin_super_arg__listen;

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:84:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_alias_mixin_super_arg__listen() async {
  p('fixture.dart:93:14 flow_alias_mixin_super_arg__listen');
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

class Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:110:7 Bsflow_alias_mixin_super_arg__awaitfor.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__awaitfor on Bsflow_alias_mixin_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:116:7 Mxflow_alias_mixin_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__awaitfor = Bsflow_alias_mixin_super_arg__awaitfor with Mxflow_alias_mixin_super_arg__awaitfor;

Future<void> flow_alias_mixin_super_arg__awaitfor() async {
  p('fixture.dart:123:14 flow_alias_mixin_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:137:7 Bsctrl_1__await.pass');
    return v;
  }
}
mixin Mxctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:143:7 Mxctrl_1__await.pass');
    return super.pass(v);
  }
}
class ABctrl_1__await = Bsctrl_1__await with Mxctrl_1__await;

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:150:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:159:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:166:7 Bsctrl_1__then.pass');
    return v;
  }
}
mixin Mxctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:172:7 Mxctrl_1__then.pass');
    return super.pass(v);
  }
}
class ABctrl_1__then = Bsctrl_1__then with Mxctrl_1__then;

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:179:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:188:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:196:7 Bsctrl_1__listen.pass');
    return v;
  }
}
mixin Mxctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:202:7 Mxctrl_1__listen.pass');
    return super.pass(v);
  }
}
class ABctrl_1__listen = Bsctrl_1__listen with Mxctrl_1__listen;

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__listen();
  final r = h.pass(a);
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

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:235:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}
mixin Mxctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:241:7 Mxctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}
class ABctrl_1__awaitfor = Bsctrl_1__awaitfor with Mxctrl_1__awaitfor;

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:248:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsflow_alias_mixin_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:262:10 Bsflow_alias_mixin_super_arg_string__await.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__await on Bsflow_alias_mixin_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:268:10 Mxflow_alias_mixin_super_arg_string__await.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__await = Bsflow_alias_mixin_super_arg_string__await with Mxflow_alias_mixin_super_arg_string__await;

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:275:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__await() async {
  p('fixture.dart:284:14 flow_alias_mixin_super_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:291:10 Bsflow_alias_mixin_super_arg_string__then.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__then on Bsflow_alias_mixin_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:297:10 Mxflow_alias_mixin_super_arg_string__then.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__then = Bsflow_alias_mixin_super_arg_string__then with Mxflow_alias_mixin_super_arg_string__then;

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:304:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__then() async {
  p('fixture.dart:313:14 flow_alias_mixin_super_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bsflow_alias_mixin_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:321:10 Bsflow_alias_mixin_super_arg_string__listen.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__listen on Bsflow_alias_mixin_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:327:10 Mxflow_alias_mixin_super_arg_string__listen.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__listen = Bsflow_alias_mixin_super_arg_string__listen with Mxflow_alias_mixin_super_arg_string__listen;

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:334:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_alias_mixin_super_arg_string__listen() async {
  p('fixture.dart:343:14 flow_alias_mixin_super_arg_string__listen');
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

class Bsflow_alias_mixin_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:360:10 Bsflow_alias_mixin_super_arg_string__awaitfor.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__awaitfor on Bsflow_alias_mixin_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:366:10 Mxflow_alias_mixin_super_arg_string__awaitfor.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__awaitfor = Bsflow_alias_mixin_super_arg_string__awaitfor with Mxflow_alias_mixin_super_arg_string__awaitfor;

Future<void> flow_alias_mixin_super_arg_string__awaitfor() async {
  p('fixture.dart:373:14 flow_alias_mixin_super_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

class Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:387:10 Bsctrl_2__await.pass');
    return v;
  }
}
mixin Mxctrl_2__await on Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:393:10 Mxctrl_2__await.pass');
    return super.pass(v);
  }
}
class ABctrl_2__await = Bsctrl_2__await with Mxctrl_2__await;

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:400:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:409:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:416:10 Bsctrl_2__then.pass');
    return v;
  }
}
mixin Mxctrl_2__then on Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:422:10 Mxctrl_2__then.pass');
    return super.pass(v);
  }
}
class ABctrl_2__then = Bsctrl_2__then with Mxctrl_2__then;

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:429:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:438:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:446:10 Bsctrl_2__listen.pass');
    return v;
  }
}
mixin Mxctrl_2__listen on Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:452:10 Mxctrl_2__listen.pass');
    return super.pass(v);
  }
}
class ABctrl_2__listen = Bsctrl_2__listen with Mxctrl_2__listen;

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:459:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__listen();
  final r = h.pass(a);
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

class Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:485:10 Bsctrl_2__awaitfor.pass');
    return v;
  }
}
mixin Mxctrl_2__awaitfor on Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:491:10 Mxctrl_2__awaitfor.pass');
    return super.pass(v);
  }
}
class ABctrl_2__awaitfor = Bsctrl_2__awaitfor with Mxctrl_2__awaitfor;

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:498:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__await': flow_alias_mixin_super_arg__await, 'flow_alias_mixin_super_arg__then': flow_alias_mixin_super_arg__then, 'flow_alias_mixin_super_arg__listen': flow_alias_mixin_super_arg__listen, 'flow_alias_mixin_super_arg__awaitfor': flow_alias_mixin_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_alias_mixin_super_arg_string__await': flow_alias_mixin_super_arg_string__await, 'flow_alias_mixin_super_arg_string__then': flow_alias_mixin_super_arg_string__then, 'flow_alias_mixin_super_arg_string__listen': flow_alias_mixin_super_arg_string__listen, 'flow_alias_mixin_super_arg_string__awaitfor': flow_alias_mixin_super_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
