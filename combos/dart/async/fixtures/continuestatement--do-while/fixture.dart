import 'package:rivus_bench_rt/rt.dart';
import 'dart:async';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

Future<void> ctxAwaitE(int ctxSrc) async {
  p('fixture.dart:11:14 ctxAwaitE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_after__await() async {
  p('fixture.dart:27:14 flow_continue_do_after__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:33:14 ctxThenE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_after__then() async {
  p('fixture.dart:49:14 flow_continue_do_after__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:56:14 ctxListenE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_after__listen() async {
  p('fixture.dart:72:14 flow_continue_do_after__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:77:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_continue_do_after__awaitfor() async {
  p('fixture.dart:88:14 flow_continue_do_after__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:108:14 ctxAwaitI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_cond__await() async {
  p('fixture.dart:124:14 flow_continue_do_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:130:14 ctxThenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_cond__then() async {
  p('fixture.dart:146:14 flow_continue_do_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:153:14 ctxListenI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> flow_continue_do_cond__listen() async {
  p('fixture.dart:169:14 flow_continue_do_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:174:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_continue_do_cond__awaitfor() async {
  p('fixture.dart:185:14 flow_continue_do_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:205:14 ctxAwaitC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:221:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:227:14 ctxThenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:243:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:250:14 ctxListenC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:266:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:271:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:282:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = 20;
    } while (n < 2);
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:302:14 ctxAwaitSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

Future<void> flow_continue_do_after_string__await() async {
  p('fixture.dart:318:14 flow_continue_do_after_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:324:14 ctxThenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

Future<void> flow_continue_do_after_string__then() async {
  p('fixture.dart:340:14 flow_continue_do_after_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:347:14 ctxListenSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = ctxSrc;
  } while (n < 2);
  sinkString(x);
}

Future<void> flow_continue_do_after_string__listen() async {
  p('fixture.dart:363:14 flow_continue_do_after_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:368:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_continue_do_after_string__awaitfor() async {
  p('fixture.dart:379:14 flow_continue_do_after_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = "c40";
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = ctxSrc;
    } while (n < 2);
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:399:14 ctxAwaitSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:415:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:421:14 ctxThenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:437:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:444:14 ctxListenSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:460:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:465:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:476:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    var n = 0;
    do {
      n++;
      if (c >= 0 && d()) {
        continue;
      }
      x = "c20";
    } while (n < 2);
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_do_after__await': flow_continue_do_after__await, 'flow_continue_do_after__then': flow_continue_do_after__then, 'flow_continue_do_after__listen': flow_continue_do_after__listen, 'flow_continue_do_after__awaitfor': flow_continue_do_after__awaitfor, 'flow_continue_do_cond__await': flow_continue_do_cond__await, 'flow_continue_do_cond__then': flow_continue_do_cond__then, 'flow_continue_do_cond__listen': flow_continue_do_cond__listen, 'flow_continue_do_cond__awaitfor': flow_continue_do_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_continue_do_after_string__await': flow_continue_do_after_string__await, 'flow_continue_do_after_string__then': flow_continue_do_after_string__then, 'flow_continue_do_after_string__listen': flow_continue_do_after_string__listen, 'flow_continue_do_after_string__awaitfor': flow_continue_do_after_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
