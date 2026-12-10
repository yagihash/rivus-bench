import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:16:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:20:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__await() async {
  p('fixture.dart:29:14 flow_invoke_arg__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:35:14 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:40:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:44:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__then() async {
  p('fixture.dart:53:14 flow_invoke_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:60:14 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:65:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:69:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__listen() async {
  p('fixture.dart:78:14 flow_invoke_arg__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:83:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:94:14 ctxListenAE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:99:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:103:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_invoke_arg__listen_async() async {
  p('fixture.dart:112:14 flow_invoke_arg__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:117:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_invoke_arg__awaitfor() async {
  p('fixture.dart:128:14 flow_invoke_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:136:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:140:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:150:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:155:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:159:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__await() async {
  p('fixture.dart:168:14 flow_callee_choice__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:174:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:179:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:183:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__then() async {
  p('fixture.dart:192:14 flow_callee_choice__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:199:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:204:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:208:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__listen() async {
  p('fixture.dart:217:14 flow_callee_choice__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:222:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:233:14 ctxListenAI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:238:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:242:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__listen_async() async {
  p('fixture.dart:251:14 flow_callee_choice__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:256:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_callee_choice__awaitfor() async {
  p('fixture.dart:267:14 flow_callee_choice__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:275:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:279:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:289:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:294:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:298:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:307:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:313:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:318:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:322:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:331:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:338:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:343:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:347:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:356:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:361:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:372:14 ctxListenAC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:377:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:381:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:390:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:395:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:406:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:414:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:418:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:428:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:433:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:437:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__await() async {
  p('fixture.dart:446:14 flow_invoke_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:452:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:457:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:461:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__then() async {
  p('fixture.dart:470:14 flow_invoke_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:477:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:482:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:486:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__listen() async {
  p('fixture.dart:495:14 flow_invoke_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:500:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:511:14 ctxListenASE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:516:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:520:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__listen_async() async {
  p('fixture.dart:529:14 flow_invoke_arg_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:534:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_invoke_arg_string__awaitfor() async {
  p('fixture.dart:545:14 flow_invoke_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:553:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:557:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:567:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:572:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:576:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:585:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:591:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:596:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:600:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:609:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:616:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:621:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:625:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:634:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:639:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:650:14 ctxListenASC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:655:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:659:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:668:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:673:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:684:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:692:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:696:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__await': flow_invoke_arg__await, 'flow_invoke_arg__then': flow_invoke_arg__then, 'flow_invoke_arg__listen': flow_invoke_arg__listen, 'flow_invoke_arg__listen_async': flow_invoke_arg__listen_async, 'flow_invoke_arg__awaitfor': flow_invoke_arg__awaitfor, 'flow_callee_choice__await': flow_callee_choice__await, 'flow_callee_choice__then': flow_callee_choice__then, 'flow_callee_choice__listen': flow_callee_choice__listen, 'flow_callee_choice__listen_async': flow_callee_choice__listen_async, 'flow_callee_choice__awaitfor': flow_callee_choice__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_invoke_arg_string__await': flow_invoke_arg_string__await, 'flow_invoke_arg_string__then': flow_invoke_arg_string__then, 'flow_invoke_arg_string__listen': flow_invoke_arg_string__listen, 'flow_invoke_arg_string__listen_async': flow_invoke_arg_string__listen_async, 'flow_invoke_arg_string__awaitfor': flow_invoke_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
