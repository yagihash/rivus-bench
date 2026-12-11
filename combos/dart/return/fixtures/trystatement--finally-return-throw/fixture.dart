import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown__call(int a, int b, int e, int c) {
  p('fixture.dart:13:5 gflow_frt_thrown__call');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:28:5 ctxCallE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

void flow_frt_thrown__call() {
  p('fixture.dart:45:6 flow_frt_thrown__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__generic(int a, int b, int e, int c) {
  p('fixture.dart:52:5 gflow_frt_thrown__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__generic() {
  p('fixture.dart:67:6 flow_frt_thrown__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:74:5 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

int gflow_frt_thrown__file(int a, int b, int e, int c) {
  p('fixture.dart:92:5 gflow_frt_thrown__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__file() {
  p('fixture.dart:107:6 flow_frt_thrown__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_frt_thrown__pkg() {
  p('fixture.dart:114:6 flow_frt_thrown__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__closure(int a, int b, int e, int c) {
  p('fixture.dart:121:5 gflow_frt_thrown__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown__closure() {
  p('fixture.dart:136:6 flow_frt_thrown__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:139:17 func-lit');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gflow_frt_thrown__iface(int a, int b, int e, int c) {
  p('fixture.dart:159:5 gflow_frt_thrown__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:179:7 CtxImplE.run');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

void flow_frt_thrown__iface() {
  p('fixture.dart:197:6 flow_frt_thrown__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frt_thrown__field(int a, int b, int e, int c) {
  p('fixture.dart:205:5 gflow_frt_thrown__field');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:223:8 CtxBoxE.run');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__field(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    this.f = x;
  }
}

void flow_frt_thrown__field() {
  p('fixture.dart:241:6 flow_frt_thrown__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frt_thrown__elem(int a, int b, int e, int c) {
  p('fixture.dart:250:5 gflow_frt_thrown__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:265:11 ctxElemE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return <int>[x];
}

void flow_frt_thrown__elem() {
  p('fixture.dart:282:6 flow_frt_thrown__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gflow_frt_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:290:5 gflow_frt_cond__call');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:305:5 ctxCallI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

void flow_frt_cond__call() {
  p('fixture.dart:322:6 flow_frt_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:329:5 gflow_frt_cond__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__generic() {
  p('fixture.dart:344:6 flow_frt_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:351:5 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

int gflow_frt_cond__file(int a, int b, int e, int c) {
  p('fixture.dart:369:5 gflow_frt_cond__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__file() {
  p('fixture.dart:384:6 flow_frt_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_frt_cond__pkg() {
  p('fixture.dart:391:6 flow_frt_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:398:5 gflow_frt_cond__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond__closure() {
  p('fixture.dart:413:6 flow_frt_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:416:17 func-lit');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gflow_frt_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:436:5 gflow_frt_cond__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:456:7 CtxImplI.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

void flow_frt_cond__iface() {
  p('fixture.dart:474:6 flow_frt_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frt_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:482:5 gflow_frt_cond__field');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:500:8 CtxBoxI.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__field(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    this.f = x;
  }
}

void flow_frt_cond__field() {
  p('fixture.dart:518:6 flow_frt_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frt_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:527:5 gflow_frt_cond__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:542:11 ctxElemI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return <int>[x];
}

void flow_frt_cond__elem() {
  p('fixture.dart:559:6 flow_frt_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:567:5 gctrl_1__call');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:582:5 ctxCallC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__call(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:599:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:606:5 gctrl_1__generic');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__generic() {
  p('fixture.dart:621:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:628:5 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__generic(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return x;
}

int gctrl_1__file(int a, int b, int e, int c) {
  p('fixture.dart:646:5 gctrl_1__file');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__file() {
  p('fixture.dart:661:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:668:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:675:5 gctrl_1__closure');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1__closure() {
  p('fixture.dart:690:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:693:17 func-lit');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__closure(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:713:5 gctrl_1__iface');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:733:7 CtxImplC.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__iface(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:751:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:759:5 gctrl_1__field');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:777:8 CtxBoxC.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__field(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:795:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:804:5 gctrl_1__elem');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:819:11 ctxElemC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__elem(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:836:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gflow_frt_thrown__mixin(int a, int b, int e, int c) {
  p('fixture.dart:844:5 gflow_frt_thrown__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:860:7 CtxMixinE.run');
    var x = 0;
    final a = ctxSrc;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = 50;
    try {
      final r = gflow_frt_thrown__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_frt_thrown__mixin() {
  p('fixture.dart:880:6 flow_frt_thrown__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int gflow_frt_cond__mixin(int a, int b, int e, int c) {
  p('fixture.dart:888:5 gflow_frt_cond__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:904:7 CtxMixinI.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = ctxSrc;
    final u = 50;
    try {
      final r = gflow_frt_cond__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

class CtxHostI with CtxMixinI {}

void flow_frt_cond__mixin() {
  p('fixture.dart:924:6 flow_frt_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

int gctrl_1__mixin(int a, int b, int e, int c) {
  p('fixture.dart:932:5 gctrl_1__mixin');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:948:7 CtxMixinC.run');
    var x = 0;
    final a = 10;
    final b = 20;
    final e = 30;
    final c = 40;
    final u = ctxSrc;
    try {
      final r = gctrl_1__mixin(a, b, e, c);
      x = r;
    } catch (err) {
      x = err as int;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:968:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__call': flow_frt_thrown__call, 'flow_frt_thrown__generic': flow_frt_thrown__generic, 'flow_frt_thrown__file': flow_frt_thrown__file, 'flow_frt_thrown__pkg': flow_frt_thrown__pkg, 'flow_frt_thrown__closure': flow_frt_thrown__closure, 'flow_frt_thrown__iface': flow_frt_thrown__iface, 'flow_frt_thrown__field': flow_frt_thrown__field, 'flow_frt_thrown__elem': flow_frt_thrown__elem, 'flow_frt_cond__call': flow_frt_cond__call, 'flow_frt_cond__generic': flow_frt_cond__generic, 'flow_frt_cond__file': flow_frt_cond__file, 'flow_frt_cond__pkg': flow_frt_cond__pkg, 'flow_frt_cond__closure': flow_frt_cond__closure, 'flow_frt_cond__iface': flow_frt_cond__iface, 'flow_frt_cond__field': flow_frt_cond__field, 'flow_frt_cond__elem': flow_frt_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_frt_thrown__mixin': flow_frt_thrown__mixin, 'flow_frt_cond__mixin': flow_frt_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
