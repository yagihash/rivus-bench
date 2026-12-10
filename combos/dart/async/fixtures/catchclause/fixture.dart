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
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__await() async {
  p('fixture.dart:31:14 flow_catch_int__await');
  final ctxS = source();
  await ctxAwaitE(ctxS);
}

Future<void> ctxThenE(int ctxSrc) async {
  p('fixture.dart:37:14 ctxThenE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__then() async {
  p('fixture.dart:57:14 flow_catch_int__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenE);
}

Future<void> ctxListenE(int ctxSrc) async {
  p('fixture.dart:64:14 ctxListenE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__listen() async {
  p('fixture.dart:84:14 flow_catch_int__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:89:68 func-lit');
    ctxPending = ctxListenE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAE(int ctxSrc) async {
  p('fixture.dart:100:14 ctxListenAE');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_int__listen_async() async {
  p('fixture.dart:120:14 flow_catch_int__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:125:68 func-lit');
    ctxPending = ctxListenAE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_int__awaitfor() async {
  p('fixture.dart:136:14 flow_catch_int__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 40;
    final u = 50;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitI(int ctxSrc) async {
  p('fixture.dart:160:14 ctxAwaitI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__await() async {
  p('fixture.dart:180:14 flow_catch_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:186:14 ctxThenI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__then() async {
  p('fixture.dart:206:14 flow_catch_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:213:14 ctxListenI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__listen() async {
  p('fixture.dart:233:14 flow_catch_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:238:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAI(int ctxSrc) async {
  p('fixture.dart:249:14 ctxListenAI');
  var x = 10;
  final c = ctxSrc;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> flow_catch_cond__listen_async() async {
  p('fixture.dart:269:14 flow_catch_cond__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:274:68 func-lit');
    ctxPending = ctxListenAI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_cond__awaitfor() async {
  p('fixture.dart:285:14 flow_catch_cond__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = ctxSrc;
    final u = 50;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitC(int ctxSrc) async {
  p('fixture.dart:309:14 ctxAwaitC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__await() async {
  p('fixture.dart:329:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:335:14 ctxThenC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__then() async {
  p('fixture.dart:355:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:362:14 ctxListenC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__listen() async {
  p('fixture.dart:382:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:387:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenAC(int ctxSrc) async {
  p('fixture.dart:398:14 ctxListenAC');
  var x = 10;
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

Future<void> ctrl_1__listen_async() async {
  p('fixture.dart:418:14 ctrl_1__listen_async');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>();
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:423:68 func-lit');
    ctxPending = ctxListenAC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:434:14 ctrl_1__awaitfor');
  final ctxS = source();
  final ctxStream = Stream<int>.fromIterable(<int>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = 10;
    final c = 40;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 30;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = 20;
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

Future<void> ctxAwaitSE(String ctxSrc) async {
  p('fixture.dart:458:14 ctxAwaitSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__await() async {
  p('fixture.dart:478:14 flow_catch_int_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:484:14 ctxThenSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__then() async {
  p('fixture.dart:504:14 flow_catch_int_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:511:14 ctxListenSE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__listen() async {
  p('fixture.dart:531:14 flow_catch_int_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:536:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASE(String ctxSrc) async {
  p('fixture.dart:547:14 ctxListenASE');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> flow_catch_int_string__listen_async() async {
  p('fixture.dart:567:14 flow_catch_int_string__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:572:74 func-lit');
    ctxPending = ctxListenASE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_int_string__awaitfor() async {
  p('fixture.dart:583:14 flow_catch_int_string__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 40;
    final u = "c50";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = "c20";
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

Future<void> ctxAwaitSC(String ctxSrc) async {
  p('fixture.dart:607:14 ctxAwaitSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__await() async {
  p('fixture.dart:627:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:633:14 ctxThenSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__then() async {
  p('fixture.dart:653:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:660:14 ctxListenSC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen() async {
  p('fixture.dart:680:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:685:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctxListenASC(String ctxSrc) async {
  p('fixture.dart:696:14 ctxListenASC');
  var x = "c10";
  final c = 40;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c30";
    }
    if (d()) {
      throw true;
    }
  } on bool catch (e) {
    x = "c20";
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

Future<void> ctrl_2__listen_async() async {
  p('fixture.dart:716:14 ctrl_2__listen_async');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>();
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:721:74 func-lit');
    ctxPending = ctxListenASC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:732:14 ctrl_2__awaitfor');
  final ctxS = sourceString();
  final ctxStream = Stream<String>.fromIterable(<String>[ctxS]);
  await for (final ctxSrc in ctxStream) {
    var x = "c10";
    final c = 40;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c30";
      }
      if (d()) {
        throw true;
      }
    } on bool catch (e) {
      x = "c20";
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_int__await': flow_catch_int__await, 'flow_catch_int__then': flow_catch_int__then, 'flow_catch_int__listen': flow_catch_int__listen, 'flow_catch_int__listen_async': flow_catch_int__listen_async, 'flow_catch_int__awaitfor': flow_catch_int__awaitfor, 'flow_catch_cond__await': flow_catch_cond__await, 'flow_catch_cond__then': flow_catch_cond__then, 'flow_catch_cond__listen': flow_catch_cond__listen, 'flow_catch_cond__listen_async': flow_catch_cond__listen_async, 'flow_catch_cond__awaitfor': flow_catch_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__listen_async': ctrl_1__listen_async, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_catch_int_string__await': flow_catch_int_string__await, 'flow_catch_int_string__then': flow_catch_int_string__then, 'flow_catch_int_string__listen': flow_catch_int_string__listen, 'flow_catch_int_string__listen_async': flow_catch_int_string__listen_async, 'flow_catch_int_string__awaitfor': flow_catch_int_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__listen_async': ctrl_2__listen_async, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
