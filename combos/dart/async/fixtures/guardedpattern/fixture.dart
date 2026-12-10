import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__await() async {
  p('fixture.dart:23:14 flow_guarded_bind__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:29:14 ctxThenE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__then() async {
  p('fixture.dart:41:14 flow_guarded_bind__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:48:14 ctxListenE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__listen() async {
  p('fixture.dart:60:14 flow_guarded_bind__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:65:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:76:14 ctxListenAE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind__listen_async() async {
  p('fixture.dart:88:14 flow_guarded_bind__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:93:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_guarded_bind__awaitfor() async {
  p('fixture.dart:104:14 flow_guarded_bind__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = ctxSrc;
    final u = 20;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:120:14 ctxAwaitC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:132:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:138:14 ctxThenC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:150:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:157:14 ctxListenC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:169:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:185:14 ctxListenAC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:197:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:213:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final int o = 10;
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sink(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:229:14 ctxAwaitSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__await() async {
  p('fixture.dart:241:14 flow_guarded_bind_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:247:14 ctxThenSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__then() async {
  p('fixture.dart:259:14 flow_guarded_bind_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:266:14 ctxListenSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__listen() async {
  p('fixture.dart:278:14 flow_guarded_bind_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:283:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:294:14 ctxListenASE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> flow_guarded_bind_string__listen_async() async {
  p('fixture.dart:306:14 flow_guarded_bind_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:311:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_guarded_bind_string__awaitfor() async {
  p('fixture.dart:322:14 flow_guarded_bind_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String o = ctxSrc;
    final u = "c20";
    switch (o) {
      case var x when d():
        sinkString(x);
      default:
        break;
    }
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:338:14 ctxAwaitSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:350:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:356:14 ctxThenSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:368:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:375:14 ctxListenSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:387:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:392:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:403:14 ctxListenASC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:415:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:420:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:431:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final String o = "c10";
    final u = ctxSrc;
    switch (o) {
      case var x when d():
        sinkString(x);
      default:
        break;
    }
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind__await': flow_guarded_bind__await, 'flow_guarded_bind__then': flow_guarded_bind__then, 'flow_guarded_bind__listen': flow_guarded_bind__listen, 'flow_guarded_bind__listen_async': flow_guarded_bind__listen_async, 'flow_guarded_bind__awaitfor': flow_guarded_bind__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_guarded_bind_string__await': flow_guarded_bind_string__await, 'flow_guarded_bind_string__then': flow_guarded_bind_string__then, 'flow_guarded_bind_string__listen': flow_guarded_bind_string__listen, 'flow_guarded_bind_string__listen_async': flow_guarded_bind_string__listen_async, 'flow_guarded_bind_string__awaitfor': flow_guarded_bind_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
