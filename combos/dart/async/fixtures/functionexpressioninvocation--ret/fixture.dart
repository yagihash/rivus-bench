import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<int> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:13 ctxAwaitE');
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
  return r;
}

Future<void> flow_invoke_arg__await() async {
  p('fixture.dart:29:14 flow_invoke_arg__await');
  final ctxS = source();
  final ctxR = await ctxAwaitE(ctxS);
  sink(ctxR);
}

Future<int> ctxThenE(int ctxSrc) async {
  p('fixture.dart:36:13 ctxThenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:41:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:45:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_invoke_arg__then() async {
  p('fixture.dart:54:14 flow_invoke_arg__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenE);
  sink(ctxR);
}

Future<int> ctxListenE(int ctxSrc) async {
  p('fixture.dart:62:13 ctxListenE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('fixture.dart:67:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:71:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_invoke_arg__listen() async {
  p('fixture.dart:80:14 flow_invoke_arg__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:85:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenE(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_invoke_arg__awaitfor() async {
  p('fixture.dart:97:14 flow_invoke_arg__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final f1 = (int x) {
      p('fixture.dart:106:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:110:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:121:13 ctxAwaitI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:126:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:130:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_callee_choice__await() async {
  p('fixture.dart:139:14 flow_callee_choice__await');
  final ctxS = source();
  final ctxR = await ctxAwaitI(ctxS);
  sink(ctxR);
}

Future<int> ctxThenI(int ctxSrc) async {
  p('fixture.dart:146:13 ctxThenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:151:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:155:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_callee_choice__then() async {
  p('fixture.dart:164:14 flow_callee_choice__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenI);
  sink(ctxR);
}

Future<int> ctxListenI(int ctxSrc) async {
  p('fixture.dart:172:13 ctxListenI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:177:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:181:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> flow_callee_choice__listen() async {
  p('fixture.dart:190:14 flow_callee_choice__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:195:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenI(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> flow_callee_choice__awaitfor() async {
  p('fixture.dart:207:14 flow_callee_choice__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:216:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:220:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

Future<int> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:231:13 ctxAwaitC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:236:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:240:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:249:14 ctrl_1__await');
  final ctxS = source();
  final ctxR = await ctxAwaitC(ctxS);
  sink(ctxR);
}

Future<int> ctxThenC(int ctxSrc) async {
  p('fixture.dart:256:13 ctxThenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:261:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:265:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:274:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  final ctxR = await ctxF.then(ctxThenC);
  sink(ctxR);
}

Future<int> ctxListenC(int ctxSrc) async {
  p('fixture.dart:282:13 ctxListenC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('fixture.dart:287:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('fixture.dart:291:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  return r;
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:300:14 ctrl_1__listen');
  final ctxS = source();
  late int ctxGot;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:305:68 func-lit');
    ctxGot = ctxV;
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  final int ctxR = await ctxListenC(ctxS);
  ctxCtl.add(ctxR);
  ctxCtl.close();
  await ctxDone;
  sink(ctxGot);
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:317:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  late int ctxGot;
  await for (final ctxSrc in ctxStream) {
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final f1 = (int x) {
      p('fixture.dart:326:16 func-lit');
      return x + -5;
    };
    final f2 = (int x) {
      p('fixture.dart:330:16 func-lit');
      return x;
    };
    final g = c >= 0 && d() ? f1 : f2;
    final r = (g)(a);
    ctxGot = r;
  }
  sink(ctxGot);
}

final Map<String, dynamic Function()> flowVariants = {'flow_invoke_arg__await': flow_invoke_arg__await, 'flow_invoke_arg__then': flow_invoke_arg__then, 'flow_invoke_arg__listen': flow_invoke_arg__listen, 'flow_invoke_arg__awaitfor': flow_invoke_arg__awaitfor, 'flow_callee_choice__await': flow_callee_choice__await, 'flow_callee_choice__then': flow_callee_choice__then, 'flow_callee_choice__listen': flow_callee_choice__listen, 'flow_callee_choice__awaitfor': flow_callee_choice__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor};
