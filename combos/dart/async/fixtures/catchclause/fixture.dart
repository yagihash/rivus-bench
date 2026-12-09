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

Future<void> flow_catch_int__awaitfor() async {
  p('fixture.dart:100:14 flow_catch_int__awaitfor');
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
  p('fixture.dart:124:14 ctxAwaitI');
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
  p('fixture.dart:144:14 flow_catch_cond__await');
  final ctxS = source();
  await ctxAwaitI(ctxS);
}

Future<void> ctxThenI(int ctxSrc) async {
  p('fixture.dart:150:14 ctxThenI');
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
  p('fixture.dart:170:14 flow_catch_cond__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenI);
}

Future<void> ctxListenI(int ctxSrc) async {
  p('fixture.dart:177:14 ctxListenI');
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
  p('fixture.dart:197:14 flow_catch_cond__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:202:68 func-lit');
    ctxPending = ctxListenI(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_cond__awaitfor() async {
  p('fixture.dart:213:14 flow_catch_cond__awaitfor');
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
  p('fixture.dart:237:14 ctxAwaitC');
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
  p('fixture.dart:257:14 ctrl_1__await');
  final ctxS = source();
  await ctxAwaitC(ctxS);
}

Future<void> ctxThenC(int ctxSrc) async {
  p('fixture.dart:263:14 ctxThenC');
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
  p('fixture.dart:283:14 ctrl_1__then');
  final ctxS = source();
  final Future<int> ctxF = Future<int>.value(ctxS);
  await ctxF.then(ctxThenC);
}

Future<void> ctxListenC(int ctxSrc) async {
  p('fixture.dart:290:14 ctxListenC');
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
  p('fixture.dart:310:14 ctrl_1__listen');
  final ctxS = source();
  Future<void>? ctxPending;
  final StreamController<int> ctxCtl = StreamController<int>(sync: true);
  final StreamSubscription<int> ctxSub = ctxCtl.stream.listen((int ctxV) {
    p('fixture.dart:315:68 func-lit');
    ctxPending = ctxListenC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_1__awaitfor() async {
  p('fixture.dart:326:14 ctrl_1__awaitfor');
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
  p('fixture.dart:350:14 ctxAwaitSE');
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
  p('fixture.dart:370:14 flow_catch_int_string__await');
  final ctxS = sourceString();
  await ctxAwaitSE(ctxS);
}

Future<void> ctxThenSE(String ctxSrc) async {
  p('fixture.dart:376:14 ctxThenSE');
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
  p('fixture.dart:396:14 flow_catch_int_string__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSE);
}

Future<void> ctxListenSE(String ctxSrc) async {
  p('fixture.dart:403:14 ctxListenSE');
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
  p('fixture.dart:423:14 flow_catch_int_string__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:428:74 func-lit');
    ctxPending = ctxListenSE(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> flow_catch_int_string__awaitfor() async {
  p('fixture.dart:439:14 flow_catch_int_string__awaitfor');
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
  p('fixture.dart:463:14 ctxAwaitSC');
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
  p('fixture.dart:483:14 ctrl_2__await');
  final ctxS = sourceString();
  await ctxAwaitSC(ctxS);
}

Future<void> ctxThenSC(String ctxSrc) async {
  p('fixture.dart:489:14 ctxThenSC');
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
  p('fixture.dart:509:14 ctrl_2__then');
  final ctxS = sourceString();
  final Future<String> ctxF = Future<String>.value(ctxS);
  await ctxF.then(ctxThenSC);
}

Future<void> ctxListenSC(String ctxSrc) async {
  p('fixture.dart:516:14 ctxListenSC');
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
  p('fixture.dart:536:14 ctrl_2__listen');
  final ctxS = sourceString();
  Future<void>? ctxPending;
  final StreamController<String> ctxCtl = StreamController<String>(sync: true);
  final StreamSubscription<String> ctxSub = ctxCtl.stream.listen((String ctxV) {
    p('fixture.dart:541:74 func-lit');
    ctxPending = ctxListenSC(ctxV);
  });
  final Future<void> ctxDone = ctxSub.asFuture<void>();
  ctxCtl.add(ctxS);
  ctxCtl.close();
  await ctxDone;
  await ctxPending;
}

Future<void> ctrl_2__awaitfor() async {
  p('fixture.dart:552:14 ctrl_2__awaitfor');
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

final Map<String, dynamic Function()> flowVariants = {'flow_catch_int__await': flow_catch_int__await, 'flow_catch_int__then': flow_catch_int__then, 'flow_catch_int__listen': flow_catch_int__listen, 'flow_catch_int__awaitfor': flow_catch_int__awaitfor, 'flow_catch_cond__await': flow_catch_cond__await, 'flow_catch_cond__then': flow_catch_cond__then, 'flow_catch_cond__listen': flow_catch_cond__listen, 'flow_catch_cond__awaitfor': flow_catch_cond__awaitfor, 'ctrl_1__await': ctrl_1__await, 'ctrl_1__then': ctrl_1__then, 'ctrl_1__listen': ctrl_1__listen, 'ctrl_1__awaitfor': ctrl_1__awaitfor, 'flow_catch_int_string__await': flow_catch_int_string__await, 'flow_catch_int_string__then': flow_catch_int_string__then, 'flow_catch_int_string__listen': flow_catch_int_string__listen, 'flow_catch_int_string__awaitfor': flow_catch_int_string__awaitfor, 'ctrl_2__await': ctrl_2__await, 'ctrl_2__then': ctrl_2__then, 'ctrl_2__listen': ctrl_2__listen, 'ctrl_2__awaitfor': ctrl_2__awaitfor};
