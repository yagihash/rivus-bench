import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__await() async {
  p('fixture.dart:26:14 flow_default_case__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:32:14 ctxThenE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__then() async {
  p('fixture.dart:47:14 flow_default_case__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:54:14 ctxListenE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__listen() async {
  p('fixture.dart:69:14 flow_default_case__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:74:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:85:14 ctxListenAE');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> flow_default_case__listen_async() async {
  p('fixture.dart:100:14 flow_default_case__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:105:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_default_case__awaitfor() async {
  p('fixture.dart:116:14 flow_default_case__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final u = 30;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:135:14 ctxAwaitC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:150:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:156:14 ctxThenC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:171:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:178:14 ctxListenC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:193:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:198:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:209:14 ctxListenAC');
  var x = 0;
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:224:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:229:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:240:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 0;
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = 10;
        break;
      default:
        x = 20;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:259:14 ctxAwaitSE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__await() async {
  p('fixture.dart:274:14 flow_default_case_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:280:14 ctxThenSE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__then() async {
  p('fixture.dart:295:14 flow_default_case_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:302:14 ctxListenSE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__listen() async {
  p('fixture.dart:317:14 flow_default_case_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:322:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:333:14 ctxListenASE');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = ctxSrc;
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> flow_default_case_string__listen_async() async {
  p('fixture.dart:348:14 flow_default_case_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:353:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_default_case_string__awaitfor() async {
  p('fixture.dart:364:14 flow_default_case_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final u = "c30";
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = ctxSrc;
        break;
      default:
        x = "c20";
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:383:14 ctxAwaitSC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:398:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:404:14 ctxThenSC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:419:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:426:14 ctxListenSC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:441:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:446:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:457:14 ctxListenASC');
  var x = "";
  final u = ctxSrc;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:472:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:477:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:488:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "";
    final u = ctxSrc;
    final k = d() ? 1 : 2;
    switch (k) {
      case 1:
        x = "c10";
        break;
      default:
        x = "c20";
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case__await': flow_default_case__await, 'flow_default_case__then': flow_default_case__then, 'flow_default_case__listen': flow_default_case__listen, 'flow_default_case__listen_async': flow_default_case__listen_async, 'flow_default_case__awaitfor': flow_default_case__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_default_case_string__await': flow_default_case_string__await, 'flow_default_case_string__then': flow_default_case_string__then, 'flow_default_case_string__listen': flow_default_case_string__listen, 'flow_default_case_string__listen_async': flow_default_case_string__listen_async, 'flow_default_case_string__awaitfor': flow_default_case_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
