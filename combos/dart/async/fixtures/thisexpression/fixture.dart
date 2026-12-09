import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cellflow_this_field_chain__await {
  int v = 0;
  Cellflow_this_field_chain__await put(int x) {
    p('fixture.dart:13:36 Cellflow_this_field_chain__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:20:14 ctxAwaitE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__await();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__await() async {
  p('fixture.dart:30:14 flow_this_field_chain__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

class Cellflow_this_field_chain__then {
  int v = 0;
  Cellflow_this_field_chain__then put(int x) {
    p('fixture.dart:38:35 Cellflow_this_field_chain__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:45:14 ctxThenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__then();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__then() async {
  p('fixture.dart:55:14 flow_this_field_chain__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

class Cellflow_this_field_chain__listen {
  int v = 0;
  Cellflow_this_field_chain__listen put(int x) {
    p('fixture.dart:64:37 Cellflow_this_field_chain__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:71:14 ctxListenE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> flow_this_field_chain__listen() async {
  p('fixture.dart:81:14 flow_this_field_chain__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Cellflow_this_field_chain__awaitfor {
  int v = 0;
  Cellflow_this_field_chain__awaitfor put(int x) {
    p('fixture.dart:94:39 Cellflow_this_field_chain__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> flow_this_field_chain__awaitfor() async {
  p('fixture.dart:101:14 flow_this_field_chain__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = 20;
    final c = Cellflow_this_field_chain__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

class Cellctrl_1__await {
  int v = 0;
  Cellctrl_1__await put(int x) {
    p('fixture.dart:117:21 Cellctrl_1__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:124:14 ctxAwaitC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__await();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:134:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

class Cellctrl_1__then {
  int v = 0;
  Cellctrl_1__then put(int x) {
    p('fixture.dart:142:20 Cellctrl_1__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:149:14 ctxThenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__then();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:159:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

class Cellctrl_1__listen {
  int v = 0;
  Cellctrl_1__listen put(int x) {
    p('fixture.dart:168:22 Cellctrl_1__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:175:14 ctxListenC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__listen();
  final d1 = c.put(a);
  final r = d1.v;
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

class Cellctrl_1__awaitfor {
  int v = 0;
  Cellctrl_1__awaitfor put(int x) {
    p('fixture.dart:198:24 Cellctrl_1__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:205:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = 10;
    final u = ctxSrc;
    final c = Cellctrl_1__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sink(r);
  }
}

class Cellflow_this_field_chain_string__await {
  String v = "";
  Cellflow_this_field_chain_string__await put(String x) {
    p('fixture.dart:221:43 Cellflow_this_field_chain_string__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:228:14 ctxAwaitSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__await();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__await() async {
  p('fixture.dart:238:14 flow_this_field_chain_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

class Cellflow_this_field_chain_string__then {
  String v = "";
  Cellflow_this_field_chain_string__then put(String x) {
    p('fixture.dart:246:42 Cellflow_this_field_chain_string__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:253:14 ctxThenSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__then();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__then() async {
  p('fixture.dart:263:14 flow_this_field_chain_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

class Cellflow_this_field_chain_string__listen {
  String v = "";
  Cellflow_this_field_chain_string__listen put(String x) {
    p('fixture.dart:272:44 Cellflow_this_field_chain_string__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:279:14 ctxListenSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__listen();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> flow_this_field_chain_string__listen() async {
  p('fixture.dart:289:14 flow_this_field_chain_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

class Cellflow_this_field_chain_string__awaitfor {
  String v = "";
  Cellflow_this_field_chain_string__awaitfor put(String x) {
    p('fixture.dart:302:46 Cellflow_this_field_chain_string__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> flow_this_field_chain_string__awaitfor() async {
  p('fixture.dart:309:14 flow_this_field_chain_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = ctxSrc;
    final u = "c20";
    final c = Cellflow_this_field_chain_string__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

class Cellctrl_2__await {
  String v = "";
  Cellctrl_2__await put(String x) {
    p('fixture.dart:325:21 Cellctrl_2__await.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:332:14 ctxAwaitSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__await();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:342:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

class Cellctrl_2__then {
  String v = "";
  Cellctrl_2__then put(String x) {
    p('fixture.dart:350:20 Cellctrl_2__then.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:357:14 ctxThenSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__then();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:367:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

class Cellctrl_2__listen {
  String v = "";
  Cellctrl_2__listen put(String x) {
    p('fixture.dart:376:22 Cellctrl_2__listen.put');
    this.v = x;
    return this;
  }
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:383:14 ctxListenSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__listen();
  final d1 = c.put(a);
  final r = d1.v;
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

class Cellctrl_2__awaitfor {
  String v = "";
  Cellctrl_2__awaitfor put(String x) {
    p('fixture.dart:406:24 Cellctrl_2__awaitfor.put');
    this.v = x;
    return this;
  }
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:413:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final a = "c10";
    final u = ctxSrc;
    final c = Cellctrl_2__awaitfor();
    final d1 = c.put(a);
    final r = d1.v;
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_this_field_chain__await': flow_this_field_chain__await, 'flow_this_field_chain__then': flow_this_field_chain__then, 'flow_this_field_chain__listen': flow_this_field_chain__listen, 'flow_this_field_chain__awaitfor': flow_this_field_chain__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_this_field_chain_string__await': flow_this_field_chain_string__await, 'flow_this_field_chain_string__then': flow_this_field_chain_string__then, 'flow_this_field_chain_string__listen': flow_this_field_chain_string__listen, 'flow_this_field_chain_string__awaitfor': flow_this_field_chain_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
