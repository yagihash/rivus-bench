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

Future<void> flow_invoke_arg__awaitfor() async {
  p('fixture.dart:94:14 flow_invoke_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:102:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:106:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:116:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:121:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:125:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__await() async {
  p('fixture.dart:134:14 flow_callee_choice__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:140:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:145:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:149:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__then() async {
  p('fixture.dart:158:14 flow_callee_choice__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:165:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:170:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:174:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__listen() async {
  p('fixture.dart:183:14 flow_callee_choice__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:188:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_callee_choice__awaitfor() async {
  p('fixture.dart:199:14 flow_callee_choice__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:207:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:211:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:221:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:226:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:230:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:239:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:245:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:250:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:254:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:263:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:270:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:275:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:279:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:288:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:293:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:304:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:312:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:316:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:326:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:331:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:335:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__await() async {
  p('fixture.dart:344:14 flow_invoke_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:350:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:355:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:359:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__then() async {
  p('fixture.dart:368:14 flow_invoke_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:375:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:380:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:384:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__listen() async {
  p('fixture.dart:393:14 flow_invoke_arg_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:398:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_invoke_arg_string__awaitfor() async {
  p('fixture.dart:409:14 flow_invoke_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:417:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:421:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:431:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:436:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:440:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:449:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:455:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:460:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:464:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:473:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:480:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:485:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:489:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:498:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:503:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:514:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:522:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:526:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__await': flow_invoke_arg__await, 'flow_invoke_arg__then': flow_invoke_arg__then, 'flow_invoke_arg__listen': flow_invoke_arg__listen, 'flow_invoke_arg__awaitfor': flow_invoke_arg__awaitfor, 'flow_callee_choice__await': flow_callee_choice__await, 'flow_callee_choice__then': flow_callee_choice__then, 'flow_callee_choice__listen': flow_callee_choice__listen, 'flow_callee_choice__awaitfor': flow_callee_choice__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_invoke_arg_string__await': flow_invoke_arg_string__await, 'flow_invoke_arg_string__then': flow_invoke_arg_string__then, 'flow_invoke_arg_string__listen': flow_invoke_arg_string__listen, 'flow_invoke_arg_string__awaitfor': flow_invoke_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
