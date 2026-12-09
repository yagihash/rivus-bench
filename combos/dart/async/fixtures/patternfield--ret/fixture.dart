import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_patfield_second__await {
  final int first;
  final int second;
  const Pairflow_patfield_second__await(this.first, this.second);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:17:13 ctxAwaitI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__await(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__await(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_patfield_second__await() async {
  p('fixture.dart:30:14 flow_patfield_second__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

class Pairflow_patfield_second__then {
  final int first;
  final int second;
  const Pairflow_patfield_second__then(this.first, this.second);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:43:13 ctxThenI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__then(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__then(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_patfield_second__then() async {
  p('fixture.dart:56:14 flow_patfield_second__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

class Pairflow_patfield_second__listen {
  final int first;
  final int second;
  const Pairflow_patfield_second__listen(this.first, this.second);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:70:13 ctxListenI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__listen(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__listen(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> flow_patfield_second__listen() async {
  p('fixture.dart:83:14 flow_patfield_second__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:88:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Pairflow_patfield_second__awaitfor {
  final int first;
  final int second;
  const Pairflow_patfield_second__awaitfor(this.first, this.second);
}

Future<void> flow_patfield_second__awaitfor() async {
  p('fixture.dart:106:14 flow_patfield_second__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var ctxRes = 0;
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__awaitfor(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__awaitfor(second: var v)) {
      ctxRes = v;
    }
    ctxGot = ctxRes;
  }
  sink(ctxGot);
}

class Pairctrl_1__await {
  final int first;
  final int second;
  const Pairctrl_1__await(this.first, this.second);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:131:13 ctxAwaitC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__await(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__await(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:144:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

class Pairctrl_1__then {
  final int first;
  final int second;
  const Pairctrl_1__then(this.first, this.second);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:157:13 ctxThenC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__then(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__then(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:170:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

class Pairctrl_1__listen {
  final int first;
  final int second;
  const Pairctrl_1__listen(this.first, this.second);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:184:13 ctxListenC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__listen(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__listen(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:197:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

class Pairctrl_1__awaitfor {
  final int first;
  final int second;
  const Pairctrl_1__awaitfor(this.first, this.second);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:220:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    var ctxRes = 0;
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__awaitfor(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__awaitfor(second: var v)) {
      ctxRes = v;
    }
    ctxGot = ctxRes;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__await': flow_patfield_second__await, 'flow_patfield_second__then': flow_patfield_second__then, 'flow_patfield_second__listen': flow_patfield_second__listen, 'flow_patfield_second__awaitfor': flow_patfield_second__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
