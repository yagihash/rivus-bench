import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_null_aware_arg__call {
  int m(int a) {
    p('fixture.dart:11:7 Fxflow_null_aware_arg__call.m');
    return a;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:17:5 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__call();
  final Fxflow_null_aware_arg__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void flow_null_aware_arg__call() {
  p('fixture.dart:28:6 flow_null_aware_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_arg__generic {
  int m(int a) {
    p('fixture.dart:36:7 Fxflow_null_aware_arg__generic.m');
    return a;
  }
}

void flow_null_aware_arg__generic() {
  p('fixture.dart:42:6 flow_null_aware_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:49:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__generic();
  final Fxflow_null_aware_arg__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxflow_null_aware_arg__closure {
  int m(int a) {
    p('fixture.dart:62:7 Fxflow_null_aware_arg__closure.m');
    return a;
  }
}

void flow_null_aware_arg__closure() {
  p('fixture.dart:68:6 flow_null_aware_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__closure();
    final Fxflow_null_aware_arg__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_null_aware_arg__iface {
  int m(int a) {
    p('fixture.dart:86:7 Fxflow_null_aware_arg__iface.m');
    return a;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:97:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__iface();
    final Fxflow_null_aware_arg__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void flow_null_aware_arg__iface() {
  p('fixture.dart:109:6 flow_null_aware_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_arg__field {
  int m(int a) {
    p('fixture.dart:118:7 Fxflow_null_aware_arg__field.m');
    return a;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:127:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__field();
    final Fxflow_null_aware_arg__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void flow_null_aware_arg__field() {
  p('fixture.dart:139:6 flow_null_aware_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_null_aware_arg__elem {
  int m(int a) {
    p('fixture.dart:149:7 Fxflow_null_aware_arg__elem.m');
    return a;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:155:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__elem();
  final Fxflow_null_aware_arg__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void flow_null_aware_arg__elem() {
  p('fixture.dart:166:6 flow_null_aware_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxflow_null_aware_cond__call {
  int m(int a) {
    p('fixture.dart:175:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:181:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__call();
  final Fxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void flow_null_aware_cond__call() {
  p('fixture.dart:192:6 flow_null_aware_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Fxflow_null_aware_cond__generic {
  int m(int a) {
    p('fixture.dart:200:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:206:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:213:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__generic();
  final Fxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxflow_null_aware_cond__closure {
  int m(int a) {
    p('fixture.dart:226:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:232:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:235:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__closure();
    final Fxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxflow_null_aware_cond__iface {
  int m(int a) {
    p('fixture.dart:250:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:261:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__iface();
    final Fxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:273:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxflow_null_aware_cond__field {
  int m(int a) {
    p('fixture.dart:282:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__field();
    final Fxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void flow_null_aware_cond__field() {
  p('fixture.dart:303:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxflow_null_aware_cond__elem {
  int m(int a) {
    p('fixture.dart:313:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:319:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__elem();
  final Fxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:330:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fxctrl_1__call {
  int m(int a) {
    p('fixture.dart:339:7 Fxctrl_1__call.m');
    return a;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:345:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__call();
  final Fxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:356:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fxctrl_1__generic {
  int m(int a) {
    p('fixture.dart:364:7 Fxctrl_1__generic.m');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:370:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:377:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__generic();
  final Fxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

class Fxctrl_1__closure {
  int m(int a) {
    p('fixture.dart:390:7 Fxctrl_1__closure.m');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:396:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:399:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__closure();
    final Fxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fxctrl_1__iface {
  int m(int a) {
    p('fixture.dart:414:7 Fxctrl_1__iface.m');
    return a;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:425:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__iface();
    final Fxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    return r ?? 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:437:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fxctrl_1__field {
  int m(int a) {
    p('fixture.dart:446:7 Fxctrl_1__field.m');
    return a;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:455:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__field();
    final Fxctrl_1__field? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    this.f = r ?? 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:467:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fxctrl_1__elem {
  int m(int a) {
    p('fixture.dart:477:7 Fxctrl_1__elem.m');
    return a;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:483:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__elem();
  final Fxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return <int>[r ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:494:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__call': flow_null_aware_arg__call, 'flow_null_aware_arg__generic': flow_null_aware_arg__generic, 'flow_null_aware_arg__closure': flow_null_aware_arg__closure, 'flow_null_aware_arg__iface': flow_null_aware_arg__iface, 'flow_null_aware_arg__field': flow_null_aware_arg__field, 'flow_null_aware_arg__elem': flow_null_aware_arg__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
