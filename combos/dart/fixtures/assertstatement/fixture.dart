import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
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
  p('fixture.dart:26:6 flow_assert_message__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_assert_message__generic() {
  p('fixture.dart:32:6 flow_assert_message__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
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

void flow_assert_message__file() {
  p('fixture.dart:52:6 flow_assert_message__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_assert_message__pkg() {
  p('fixture.dart:58:6 flow_assert_message__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_assert_message__closure() {
  p('fixture.dart:64:6 flow_assert_message__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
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
    p('fixture.dart:87:8 CtxImplE.run');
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
  p('fixture.dart:101:6 flow_assert_message__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_assert_message__field() {
  p('fixture.dart:112:6 flow_assert_message__field');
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
  p('fixture.dart:129:6 flow_assert_message__elem');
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
  p('fixture.dart:145:6 ctxCallI');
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
  p('fixture.dart:158:6 flow_assert_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_assert_cond__generic() {
  p('fixture.dart:164:6 flow_assert_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:170:6 ctxGenI');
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

void flow_assert_cond__file() {
  p('fixture.dart:184:6 flow_assert_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_assert_cond__pkg() {
  p('fixture.dart:190:6 flow_assert_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_assert_cond__closure() {
  p('fixture.dart:196:6 flow_assert_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:199:17 func-lit');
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
    p('fixture.dart:219:8 CtxImplI.run');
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
  p('fixture.dart:233:6 flow_assert_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_assert_cond__field() {
  p('fixture.dart:244:6 flow_assert_cond__field');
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
  p('fixture.dart:261:6 flow_assert_cond__elem');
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
  p('fixture.dart:277:6 ctxCallC');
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
  p('fixture.dart:290:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:296:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:302:6 ctxGenC');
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

void ctrl_1__file() {
  p('fixture.dart:316:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:322:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:328:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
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
    p('fixture.dart:351:8 CtxImplC.run');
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
  p('fixture.dart:365:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:376:6 ctrl_1__field');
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
  p('fixture.dart:393:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_assert_message__call': flow_assert_message__call, 'flow_assert_message__generic': flow_assert_message__generic, 'flow_assert_message__file': flow_assert_message__file, 'flow_assert_message__pkg': flow_assert_message__pkg, 'flow_assert_message__closure': flow_assert_message__closure, 'flow_assert_message__iface': flow_assert_message__iface, 'flow_assert_message__field': flow_assert_message__field, 'flow_assert_message__elem': flow_assert_message__elem, 'flow_assert_cond__call': flow_assert_cond__call, 'flow_assert_cond__generic': flow_assert_cond__generic, 'flow_assert_cond__file': flow_assert_cond__file, 'flow_assert_cond__pkg': flow_assert_cond__pkg, 'flow_assert_cond__closure': flow_assert_cond__closure, 'flow_assert_cond__iface': flow_assert_cond__iface, 'flow_assert_cond__field': flow_assert_cond__field, 'flow_assert_cond__elem': flow_assert_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
