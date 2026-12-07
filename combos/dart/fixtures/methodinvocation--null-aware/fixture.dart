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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:17:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__call();
  final Fxflow_null_aware_arg__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void flow_null_aware_arg__call() {
  p('fixture.dart:28:6 flow_null_aware_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_null_aware_arg__generic {
  int m(int a) {
    p('fixture.dart:35:7 Fxflow_null_aware_arg__generic.m');
    return a;
  }
}

void flow_null_aware_arg__generic() {
  p('fixture.dart:41:6 flow_null_aware_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:47:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__generic();
  final Fxflow_null_aware_arg__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg__closure {
  int m(int a) {
    p('fixture.dart:60:7 Fxflow_null_aware_arg__closure.m');
    return a;
  }
}

void flow_null_aware_arg__closure() {
  p('fixture.dart:66:6 flow_null_aware_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:69:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__closure();
    final Fxflow_null_aware_arg__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxflow_null_aware_arg__iface {
  int m(int a) {
    p('fixture.dart:83:7 Fxflow_null_aware_arg__iface.m');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:94:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Fxflow_null_aware_arg__iface();
    final Fxflow_null_aware_arg__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void flow_null_aware_arg__iface() {
  p('fixture.dart:106:6 flow_null_aware_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_arg__field {
  int m(int a) {
    p('fixture.dart:114:7 Fxflow_null_aware_arg__field.m');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_null_aware_arg__field() {
  p('fixture.dart:124:6 flow_null_aware_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__field();
  final Fxflow_null_aware_arg__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_arg__elem {
  int m(int a) {
    p('fixture.dart:140:7 Fxflow_null_aware_arg__elem.m');
    return a;
  }
}

void flow_null_aware_arg__elem() {
  p('fixture.dart:146:6 flow_null_aware_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__elem();
  final Fxflow_null_aware_arg__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__call {
  int m(int a) {
    p('fixture.dart:161:7 Fxflow_null_aware_cond__call.m');
    return a;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:167:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__call();
  final Fxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void flow_null_aware_cond__call() {
  p('fixture.dart:178:6 flow_null_aware_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fxflow_null_aware_cond__generic {
  int m(int a) {
    p('fixture.dart:185:7 Fxflow_null_aware_cond__generic.m');
    return a;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:191:6 flow_null_aware_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:197:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__generic();
  final Fxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__closure {
  int m(int a) {
    p('fixture.dart:210:7 Fxflow_null_aware_cond__closure.m');
    return a;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:216:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__closure();
    final Fxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxflow_null_aware_cond__iface {
  int m(int a) {
    p('fixture.dart:233:7 Fxflow_null_aware_cond__iface.m');
    return a;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:244:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Fxflow_null_aware_cond__iface();
    final Fxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:256:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fxflow_null_aware_cond__field {
  int m(int a) {
    p('fixture.dart:264:7 Fxflow_null_aware_cond__field.m');
    return a;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_null_aware_cond__field() {
  p('fixture.dart:274:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__field();
  final Fxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxflow_null_aware_cond__elem {
  int m(int a) {
    p('fixture.dart:290:7 Fxflow_null_aware_cond__elem.m');
    return a;
  }
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:296:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__elem();
  final Fxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__call {
  int m(int a) {
    p('fixture.dart:311:7 Fxctrl_1__call.m');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:317:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__call();
  final Fxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:328:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int m(int a) {
    p('fixture.dart:335:7 Fxctrl_1__generic.m');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:341:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:347:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__generic();
  final Fxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__closure {
  int m(int a) {
    p('fixture.dart:360:7 Fxctrl_1__closure.m');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:366:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:369:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__closure();
    final Fxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int m(int a) {
    p('fixture.dart:383:7 Fxctrl_1__iface.m');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:394:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Fxctrl_1__iface();
    final Fxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.m(a);
    sink(r ?? 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:406:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int m(int a) {
    p('fixture.dart:414:7 Fxctrl_1__field.m');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:424:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__field();
  final Fxctrl_1__field? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

class Fxctrl_1__elem {
  int m(int a) {
    p('fixture.dart:440:7 Fxctrl_1__elem.m');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:446:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__elem();
  final Fxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  sink(r ?? 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_arg__call': flow_null_aware_arg__call, 'flow_null_aware_arg__generic': flow_null_aware_arg__generic, 'flow_null_aware_arg__closure': flow_null_aware_arg__closure, 'flow_null_aware_arg__iface': flow_null_aware_arg__iface, 'flow_null_aware_arg__field': flow_null_aware_arg__field, 'flow_null_aware_arg__elem': flow_null_aware_arg__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
