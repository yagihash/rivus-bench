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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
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
  sink(x);
}

void flow_frt_thrown__call() {
  p('fixture.dart:42:6 flow_frt_thrown__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int gflow_frt_thrown__generic(int a, int b, int e, int c) {
  p('fixture.dart:48:5 gflow_frt_thrown__generic');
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
  p('fixture.dart:63:6 flow_frt_thrown__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:69:6 ctxGenE');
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
  sink(x);
}

int gflow_frt_thrown__closure(int a, int b, int e, int c) {
  p('fixture.dart:87:5 gflow_frt_thrown__closure');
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
  p('fixture.dart:102:6 flow_frt_thrown__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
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
    sink(x);
  };
  ctxCl();
}

int gflow_frt_thrown__iface(int a, int b, int e, int c) {
  p('fixture.dart:124:5 gflow_frt_thrown__iface');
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
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:144:8 CtxImplE.run');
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
    sink(x);
  }
}

void flow_frt_thrown__iface() {
  p('fixture.dart:162:6 flow_frt_thrown__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int gflow_frt_thrown__field(int a, int b, int e, int c) {
  p('fixture.dart:169:5 gflow_frt_thrown__field');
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
}

void flow_frt_thrown__field() {
  p('fixture.dart:188:6 flow_frt_thrown__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

int gflow_frt_thrown__elem(int a, int b, int e, int c) {
  p('fixture.dart:209:5 gflow_frt_thrown__elem');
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

void flow_frt_thrown__elem() {
  p('fixture.dart:224:6 flow_frt_thrown__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

int gflow_frt_cond__call(int a, int b, int e, int c) {
  p('fixture.dart:244:5 gflow_frt_cond__call');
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

void ctxCallI(int ctxSrc) {
  p('fixture.dart:259:6 ctxCallI');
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
  sink(x);
}

void flow_frt_cond__call() {
  p('fixture.dart:276:6 flow_frt_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

int gflow_frt_cond__generic(int a, int b, int e, int c) {
  p('fixture.dart:282:5 gflow_frt_cond__generic');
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
  p('fixture.dart:297:6 flow_frt_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:303:6 ctxGenI');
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
  sink(x);
}

int gflow_frt_cond__closure(int a, int b, int e, int c) {
  p('fixture.dart:321:5 gflow_frt_cond__closure');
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
  p('fixture.dart:336:6 flow_frt_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:339:17 func-lit');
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
    sink(x);
  };
  ctxCl();
}

int gflow_frt_cond__iface(int a, int b, int e, int c) {
  p('fixture.dart:358:5 gflow_frt_cond__iface');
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
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:378:8 CtxImplI.run');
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
    sink(x);
  }
}

void flow_frt_cond__iface() {
  p('fixture.dart:396:6 flow_frt_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

int gflow_frt_cond__field(int a, int b, int e, int c) {
  p('fixture.dart:403:5 gflow_frt_cond__field');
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
}

void flow_frt_cond__field() {
  p('fixture.dart:422:6 flow_frt_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

int gflow_frt_cond__elem(int a, int b, int e, int c) {
  p('fixture.dart:443:5 gflow_frt_cond__elem');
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

void flow_frt_cond__elem() {
  p('fixture.dart:458:6 flow_frt_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

int gctrl_1__call(int a, int b, int e, int c) {
  p('fixture.dart:478:5 gctrl_1__call');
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

void ctxCallC(int ctxSrc) {
  p('fixture.dart:493:6 ctxCallC');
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
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:510:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int gctrl_1__generic(int a, int b, int e, int c) {
  p('fixture.dart:516:5 gctrl_1__generic');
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
  p('fixture.dart:531:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:537:6 ctxGenC');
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
  sink(x);
}

int gctrl_1__closure(int a, int b, int e, int c) {
  p('fixture.dart:555:5 gctrl_1__closure');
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
  p('fixture.dart:570:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:573:17 func-lit');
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
    sink(x);
  };
  ctxCl();
}

int gctrl_1__iface(int a, int b, int e, int c) {
  p('fixture.dart:592:5 gctrl_1__iface');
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
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:612:8 CtxImplC.run');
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
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:630:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int gctrl_1__field(int a, int b, int e, int c) {
  p('fixture.dart:637:5 gctrl_1__field');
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
}

void ctrl_1__field() {
  p('fixture.dart:656:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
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
  sink(x);
}

int gctrl_1__elem(int a, int b, int e, int c) {
  p('fixture.dart:677:5 gctrl_1__elem');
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

void ctrl_1__elem() {
  p('fixture.dart:692:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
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
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown__call': flow_frt_thrown__call, 'flow_frt_thrown__generic': flow_frt_thrown__generic, 'flow_frt_thrown__closure': flow_frt_thrown__closure, 'flow_frt_thrown__iface': flow_frt_thrown__iface, 'flow_frt_thrown__field': flow_frt_thrown__field, 'flow_frt_thrown__elem': flow_frt_thrown__elem, 'flow_frt_cond__call': flow_frt_cond__call, 'flow_frt_cond__generic': flow_frt_cond__generic, 'flow_frt_cond__closure': flow_frt_cond__closure, 'flow_frt_cond__iface': flow_frt_cond__iface, 'flow_frt_cond__field': flow_frt_cond__field, 'flow_frt_cond__elem': flow_frt_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
