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
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_invoke_arg__awaitfor() async {
  p('fixture.dart:89:14 flow_invoke_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:97:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:101:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:111:14 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:116:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:120:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__await() async {
  p('fixture.dart:129:14 flow_callee_choice__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:135:14 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:140:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:144:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__then() async {
  p('fixture.dart:153:14 flow_callee_choice__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:160:14 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:165:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:169:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> flow_callee_choice__listen() async {
  p('fixture.dart:178:14 flow_callee_choice__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenI);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_callee_choice__awaitfor() async {
  p('fixture.dart:189:14 flow_callee_choice__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:197:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:201:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:211:14 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:216:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:220:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:229:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:235:14 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:240:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:244:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:253:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:260:14 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:265:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:269:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:278:14 ctrl_1__listen');
  final ctxS = source();
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen(ctxListenC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:289:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:297:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:301:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sink(r);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:311:14 ctxAwaitSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:316:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:320:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__await() async {
  p('fixture.dart:329:14 flow_invoke_arg_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:335:14 ctxThenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:340:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:344:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__then() async {
  p('fixture.dart:353:14 flow_invoke_arg_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:360:14 ctxListenSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('fixture.dart:365:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:369:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> flow_invoke_arg_string__listen() async {
  p('fixture.dart:378:14 flow_invoke_arg_string__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSE);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> flow_invoke_arg_string__awaitfor() async {
  p('fixture.dart:389:14 flow_invoke_arg_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final f1 = (String x) {
      p('fixture.dart:397:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:401:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:411:14 ctxAwaitSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:416:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:420:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:429:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:435:14 ctxThenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:440:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:444:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:453:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:460:14 ctxListenSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('fixture.dart:465:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('fixture.dart:469:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:478:14 ctrl_2__listen');
  final ctxS = sourceString();
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen(ctxListenSC);
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:489:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final f1 = (String x) {
      p('fixture.dart:497:16 func-lit');
      return x + "mark";
    };
    final f2 = (String x) {
      p('fixture.dart:501:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    sinkString(r);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__await': flow_invoke_arg__await, 'flow_invoke_arg__then': flow_invoke_arg__then, 'flow_invoke_arg__listen': flow_invoke_arg__listen, 'flow_invoke_arg__awaitfor': flow_invoke_arg__awaitfor, 'flow_callee_choice__await': flow_callee_choice__await, 'flow_callee_choice__then': flow_callee_choice__then, 'flow_callee_choice__listen': flow_callee_choice__listen, 'flow_callee_choice__awaitfor': flow_callee_choice__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_invoke_arg_string__await': flow_invoke_arg_string__await, 'flow_invoke_arg_string__then': flow_invoke_arg_string__then, 'flow_invoke_arg_string__listen': flow_invoke_arg_string__listen, 'flow_invoke_arg_string__awaitfor': flow_invoke_arg_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
