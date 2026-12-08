import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown__call(int a, int b, int e, int c) {
  p('fixture.dart:10:5 gflow_frt_thrown__call');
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
  p('fixture.dart:25:5 ctxCallE');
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
  p('fixture.dart:42:6 flow_frt_thrown__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

int gflow_frt_thrown__generic(int a, int b, int e, int c) {
  p('fixture.dart:49:5 gflow_frt_thrown__generic');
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
  p('fixture.dart:64:6 flow_frt_thrown__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:71:5 ctxGenE');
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

int gflow_frt_thrown__closure(int a, int b, int e, int c) {
  p('fixture.dart:89:5 gflow_frt_thrown__closure');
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
  p('fixture.dart:104:6 flow_frt_thrown__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:107:17 func-lit');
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
  p('fixture.dart:127:5 gflow_frt_thrown__iface');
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
    p('fixture.dart:147:7 CtxImplE.run');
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
  p('fixture.dart:165:6 flow_frt_thrown__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frt_thrown__field(int a, int b, int e, int c) {
  p('fixture.dart:173:5 gflow_frt_thrown__field');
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
    p('fixture.dart:191:8 CtxBoxE.run');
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
  p('fixture.dart:209:6 flow_frt_thrown__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frt_thrown__elem(int a, int b, int e, int c) {
  p('fixture.dart:218:5 gflow_frt_thrown__elem');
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
  p('fixture.dart:233:11 ctxElemE');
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
  p('fixture.dart:250:6 flow_frt_thrown__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gflow_frt_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:258:5 gflow_frt_cond__call');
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
  p('fixture.dart:273:5 ctxCallI');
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
  p('fixture.dart:290:6 flow_frt_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

int gflow_frt_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:297:5 gflow_frt_cond__generic');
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
  p('fixture.dart:312:6 flow_frt_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:319:5 ctxGenI');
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

int gflow_frt_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:337:5 gflow_frt_cond__closure');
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
  p('fixture.dart:352:6 flow_frt_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:355:17 func-lit');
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
  p('fixture.dart:375:5 gflow_frt_cond__iface');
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
    p('fixture.dart:395:7 CtxImplI.run');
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
  p('fixture.dart:413:6 flow_frt_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gflow_frt_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:421:5 gflow_frt_cond__field');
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
    p('fixture.dart:439:8 CtxBoxI.run');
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
  p('fixture.dart:457:6 flow_frt_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gflow_frt_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:466:5 gflow_frt_cond__elem');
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
  p('fixture.dart:481:11 ctxElemI');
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
  p('fixture.dart:498:6 flow_frt_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:506:5 gctrl_1__call');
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
  p('fixture.dart:521:5 ctxCallC');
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
  p('fixture.dart:538:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:545:5 gctrl_1__generic');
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
  p('fixture.dart:560:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:567:5 ctxGenC');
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

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:585:5 gctrl_1__closure');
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
  p('fixture.dart:600:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:603:17 func-lit');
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
  p('fixture.dart:623:5 gctrl_1__iface');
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
    p('fixture.dart:643:7 CtxImplC.run');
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
  p('fixture.dart:661:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:669:5 gctrl_1__field');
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
    p('fixture.dart:687:8 CtxBoxC.run');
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
  p('fixture.dart:705:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:714:5 gctrl_1__elem');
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
  p('fixture.dart:729:11 ctxElemC');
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
  p('fixture.dart:746:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__call': flow_frt_thrown__call, 'flow_frt_thrown__generic': flow_frt_thrown__generic, 'flow_frt_thrown__closure': flow_frt_thrown__closure, 'flow_frt_thrown__iface': flow_frt_thrown__iface, 'flow_frt_thrown__field': flow_frt_thrown__field, 'flow_frt_thrown__elem': flow_frt_thrown__elem, 'flow_frt_cond__call': flow_frt_cond__call, 'flow_frt_cond__generic': flow_frt_cond__generic, 'flow_frt_cond__closure': flow_frt_cond__closure, 'flow_frt_cond__iface': flow_frt_cond__iface, 'flow_frt_cond__field': flow_frt_cond__field, 'flow_frt_cond__elem': flow_frt_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
