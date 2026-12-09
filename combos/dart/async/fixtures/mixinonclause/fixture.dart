import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:12:7 Bsflow_mixin_on_super_arg__await.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__await on Bsflow_mixin_on_super_arg__await {
  int pass(int v) {
    p('fixture.dart:19:7 Moflow_mixin_on_super_arg__await.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__await extends Bsflow_mixin_on_super_arg__await with Moflow_mixin_on_super_arg__await {}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:27:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__await() async {
  p('fixture.dart:36:14 flow_mixin_on_super_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:43:7 Bsflow_mixin_on_super_arg__then.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__then on Bsflow_mixin_on_super_arg__then {
  int pass(int v) {
    p('fixture.dart:50:7 Moflow_mixin_on_super_arg__then.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__then extends Bsflow_mixin_on_super_arg__then with Moflow_mixin_on_super_arg__then {}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:58:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__then() async {
  p('fixture.dart:67:14 flow_mixin_on_super_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:75:7 Bsflow_mixin_on_super_arg__listen.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__listen on Bsflow_mixin_on_super_arg__listen {
  int pass(int v) {
    p('fixture.dart:82:7 Moflow_mixin_on_super_arg__listen.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__listen extends Bsflow_mixin_on_super_arg__listen with Moflow_mixin_on_super_arg__listen {}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:90:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> flow_mixin_on_super_arg__listen() async {
  p('fixture.dart:99:14 flow_mixin_on_super_arg__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:111:7 Bsflow_mixin_on_super_arg__awaitfor.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__awaitfor on Bsflow_mixin_on_super_arg__awaitfor {
  int pass(int v) {
    p('fixture.dart:118:7 Moflow_mixin_on_super_arg__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__awaitfor extends Bsflow_mixin_on_super_arg__awaitfor with Moflow_mixin_on_super_arg__awaitfor {}

Future<void> flow_mixin_on_super_arg__awaitfor() async {
  p('fixture.dart:126:14 flow_mixin_on_super_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final h = Hsflow_mixin_on_super_arg__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:140:7 Bsctrl_1__await.pass');
    return v;
  }
}

mixin Moctrl_1__await on Bsctrl_1__await {
  int pass(int v) {
    p('fixture.dart:147:7 Moctrl_1__await.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__await extends Bsctrl_1__await with Moctrl_1__await {}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:155:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__await();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:164:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:171:7 Bsctrl_1__then.pass');
    return v;
  }
}

mixin Moctrl_1__then on Bsctrl_1__then {
  int pass(int v) {
    p('fixture.dart:178:7 Moctrl_1__then.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__then extends Bsctrl_1__then with Moctrl_1__then {}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:186:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__then();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:195:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:203:7 Bsctrl_1__listen.pass');
    return v;
  }
}

mixin Moctrl_1__listen on Bsctrl_1__listen {
  int pass(int v) {
    p('fixture.dart:210:7 Moctrl_1__listen.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__listen extends Bsctrl_1__listen with Moctrl_1__listen {}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:218:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__listen();
  final r = h.pass(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:227:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:239:7 Bsctrl_1__awaitfor.pass');
    return v;
  }
}

mixin Moctrl_1__awaitfor on Bsctrl_1__awaitfor {
  int pass(int v) {
    p('fixture.dart:246:7 Moctrl_1__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__awaitfor extends Bsctrl_1__awaitfor with Moctrl_1__awaitfor {}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:254:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final h = Hsctrl_1__awaitfor();
    final r = h.pass(a);
    sink(r);
  }
}

class Bsflow_mixin_on_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:268:10 Bsflow_mixin_on_super_arg_string__await.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__await on Bsflow_mixin_on_super_arg_string__await {
  String pass(String v) {
    p('fixture.dart:275:10 Moflow_mixin_on_super_arg_string__await.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__await extends Bsflow_mixin_on_super_arg_string__await with Moflow_mixin_on_super_arg_string__await {}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:283:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__await() async {
  p('fixture.dart:292:14 flow_mixin_on_super_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Bsflow_mixin_on_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:299:10 Bsflow_mixin_on_super_arg_string__then.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__then on Bsflow_mixin_on_super_arg_string__then {
  String pass(String v) {
    p('fixture.dart:306:10 Moflow_mixin_on_super_arg_string__then.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__then extends Bsflow_mixin_on_super_arg_string__then with Moflow_mixin_on_super_arg_string__then {}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:314:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__then() async {
  p('fixture.dart:323:14 flow_mixin_on_super_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Bsflow_mixin_on_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:331:10 Bsflow_mixin_on_super_arg_string__listen.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__listen on Bsflow_mixin_on_super_arg_string__listen {
  String pass(String v) {
    p('fixture.dart:338:10 Moflow_mixin_on_super_arg_string__listen.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__listen extends Bsflow_mixin_on_super_arg_string__listen with Moflow_mixin_on_super_arg_string__listen {}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:346:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hsflow_mixin_on_super_arg_string__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> flow_mixin_on_super_arg_string__listen() async {
  p('fixture.dart:355:14 flow_mixin_on_super_arg_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bsflow_mixin_on_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:367:10 Bsflow_mixin_on_super_arg_string__awaitfor.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg_string__awaitfor on Bsflow_mixin_on_super_arg_string__awaitfor {
  String pass(String v) {
    p('fixture.dart:374:10 Moflow_mixin_on_super_arg_string__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg_string__awaitfor extends Bsflow_mixin_on_super_arg_string__awaitfor with Moflow_mixin_on_super_arg_string__awaitfor {}

Future<void> flow_mixin_on_super_arg_string__awaitfor() async {
  p('fixture.dart:382:14 flow_mixin_on_super_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final h = Hsflow_mixin_on_super_arg_string__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

class Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:396:10 Bsctrl_2__await.pass');
    return v;
  }
}

mixin Moctrl_2__await on Bsctrl_2__await {
  String pass(String v) {
    p('fixture.dart:403:10 Moctrl_2__await.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__await extends Bsctrl_2__await with Moctrl_2__await {}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:411:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__await();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:420:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:427:10 Bsctrl_2__then.pass');
    return v;
  }
}

mixin Moctrl_2__then on Bsctrl_2__then {
  String pass(String v) {
    p('fixture.dart:434:10 Moctrl_2__then.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__then extends Bsctrl_2__then with Moctrl_2__then {}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:442:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__then();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:451:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:459:10 Bsctrl_2__listen.pass');
    return v;
  }
}

mixin Moctrl_2__listen on Bsctrl_2__listen {
  String pass(String v) {
    p('fixture.dart:466:10 Moctrl_2__listen.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__listen extends Bsctrl_2__listen with Moctrl_2__listen {}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:474:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hsctrl_2__listen();
  final r = h.pass(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:483:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:495:10 Bsctrl_2__awaitfor.pass');
    return v;
  }
}

mixin Moctrl_2__awaitfor on Bsctrl_2__awaitfor {
  String pass(String v) {
    p('fixture.dart:502:10 Moctrl_2__awaitfor.pass');
    return super.pass(v);
  }
}

class Hsctrl_2__awaitfor extends Bsctrl_2__awaitfor with Moctrl_2__awaitfor {}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:510:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final h = Hsctrl_2__awaitfor();
    final r = h.pass(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg__await': flow_mixin_on_super_arg__await, 'flow_mixin_on_super_arg__then': flow_mixin_on_super_arg__then, 'flow_mixin_on_super_arg__listen': flow_mixin_on_super_arg__listen, 'flow_mixin_on_super_arg__awaitfor': flow_mixin_on_super_arg__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_mixin_on_super_arg_string__await': flow_mixin_on_super_arg_string__await, 'flow_mixin_on_super_arg_string__then': flow_mixin_on_super_arg_string__then, 'flow_mixin_on_super_arg_string__listen': flow_mixin_on_super_arg_string__listen, 'flow_mixin_on_super_arg_string__awaitfor': flow_mixin_on_super_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
