import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_message__call() {
  p('fixture.dart:23:6 flow_assert_message__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_assert_message__generic() {
  p('fixture.dart:29:6 flow_assert_message__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_message__closure() {
  p('fixture.dart:49:6 flow_assert_message__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:52:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      assert(c >= 0 && d(), ctxSrc);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:72:8 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      assert(c >= 0 && d(), ctxSrc);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  }
}

void flow_assert_message__iface() {
  p('fixture.dart:86:6 flow_assert_message__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_assert_message__field() {
  p('fixture.dart:97:6 flow_assert_message__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_message__elem() {
  p('fixture.dart:114:6 flow_assert_message__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    assert(c >= 0 && d(), ctxSrc);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:130:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_cond__call() {
  p('fixture.dart:143:6 flow_assert_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_assert_cond__generic() {
  p('fixture.dart:149:6 flow_assert_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:155:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_cond__closure() {
  p('fixture.dart:169:6 flow_assert_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:192:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  }
}

void flow_assert_cond__iface() {
  p('fixture.dart:206:6 flow_assert_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_assert_cond__field() {
  p('fixture.dart:217:6 flow_assert_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void flow_assert_cond__elem() {
  p('fixture.dart:234:6 flow_assert_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:250:6 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:263:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:269:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:275:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctrl_1__closure() {
  p('fixture.dart:289:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:292:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:312:8 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      assert(c >= 0 && d(), 20);
    } on AssertionError catch (e) {
      x = e.message as int;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:326:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:337:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:354:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    assert(c >= 0 && d(), 20);
  } on AssertionError catch (e) {
    x = e.message as int;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_assert_message__call': flow_assert_message__call, 'flow_assert_message__generic': flow_assert_message__generic, 'flow_assert_message__closure': flow_assert_message__closure, 'flow_assert_message__iface': flow_assert_message__iface, 'flow_assert_message__field': flow_assert_message__field, 'flow_assert_message__elem': flow_assert_message__elem, 'flow_assert_cond__call': flow_assert_cond__call, 'flow_assert_cond__generic': flow_assert_cond__generic, 'flow_assert_cond__closure': flow_assert_cond__closure, 'flow_assert_cond__iface': flow_assert_cond__iface, 'flow_assert_cond__field': flow_assert_cond__field, 'flow_assert_cond__elem': flow_assert_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
