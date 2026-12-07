import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__call {
  int? _n;
  int? get n {
    p('fixture.dart:12:12 Fnflow_kept__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:16:7 Fnflow_kept__call.n');
    _n = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_kept__call() {
  p('fixture.dart:35:6 flow_kept__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fnflow_kept__generic {
  int? _n;
  int? get n {
    p('fixture.dart:43:12 Fnflow_kept__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:47:7 Fnflow_kept__generic.n');
    _n = x;
  }
}

void flow_kept__generic() {
  p('fixture.dart:53:6 flow_kept__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept__closure {
  int? _n;
  int? get n {
    p('fixture.dart:75:12 Fnflow_kept__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:79:7 Fnflow_kept__closure.n');
    _n = x;
  }
}

void flow_kept__closure() {
  p('fixture.dart:85:6 flow_kept__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:88:17 func-lit');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnflow_kept__iface {
  int? _n;
  int? get n {
    p('fixture.dart:105:12 Fnflow_kept__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:109:7 Fnflow_kept__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxImplE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void flow_kept__iface() {
  p('fixture.dart:134:6 flow_kept__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fnflow_kept__field {
  int? _n;
  int? get n {
    p('fixture.dart:143:12 Fnflow_kept__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:147:7 Fnflow_kept__field.n');
    _n = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_kept__field() {
  p('fixture.dart:157:6 flow_kept__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept__elem {
  int? _n;
  int? get n {
    p('fixture.dart:176:12 Fnflow_kept__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:180:7 Fnflow_kept__elem.n');
    _n = x;
  }
}

void flow_kept__elem() {
  p('fixture.dart:186:6 flow_kept__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__call {
  int? _n;
  int? get n {
    p('fixture.dart:204:12 Fnflow_cond__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:208:7 Fnflow_cond__call.n');
    _n = x;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:214:6 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_cond__call() {
  p('fixture.dart:227:6 flow_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fnflow_cond__generic {
  int? _n;
  int? get n {
    p('fixture.dart:235:12 Fnflow_cond__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:239:7 Fnflow_cond__generic.n');
    _n = x;
  }
}

void flow_cond__generic() {
  p('fixture.dart:245:6 flow_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:251:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__closure {
  int? _n;
  int? get n {
    p('fixture.dart:267:12 Fnflow_cond__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:271:7 Fnflow_cond__closure.n');
    _n = x;
  }
}

void flow_cond__closure() {
  p('fixture.dart:277:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:280:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnflow_cond__iface {
  int? _n;
  int? get n {
    p('fixture.dart:297:12 Fnflow_cond__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:301:7 Fnflow_cond__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:312:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void flow_cond__iface() {
  p('fixture.dart:326:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fnflow_cond__field {
  int? _n;
  int? get n {
    p('fixture.dart:335:12 Fnflow_cond__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:339:7 Fnflow_cond__field.n');
    _n = x;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_cond__field() {
  p('fixture.dart:349:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__elem {
  int? _n;
  int? get n {
    p('fixture.dart:368:12 Fnflow_cond__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:372:7 Fnflow_cond__elem.n');
    _n = x;
  }
}

void flow_cond__elem() {
  p('fixture.dart:378:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__call {
  int? _n;
  int? get n {
    p('fixture.dart:396:12 Fnctrl_1__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:400:7 Fnctrl_1__call.n');
    _n = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:406:6 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:419:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fnctrl_1__generic {
  int? _n;
  int? get n {
    p('fixture.dart:427:12 Fnctrl_1__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:431:7 Fnctrl_1__generic.n');
    _n = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:437:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:443:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__closure {
  int? _n;
  int? get n {
    p('fixture.dart:459:12 Fnctrl_1__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:463:7 Fnctrl_1__closure.n');
    _n = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:469:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:472:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnctrl_1__iface {
  int? _n;
  int? get n {
    p('fixture.dart:489:12 Fnctrl_1__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:493:7 Fnctrl_1__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:504:8 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:518:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fnctrl_1__field {
  int? _n;
  int? get n {
    p('fixture.dart:527:12 Fnctrl_1__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:531:7 Fnctrl_1__field.n');
    _n = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:541:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__elem {
  int? _n;
  int? get n {
    p('fixture.dart:560:12 Fnctrl_1__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:564:7 Fnctrl_1__elem.n');
    _n = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:570:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__call': flow_kept__call, 'flow_kept__generic': flow_kept__generic, 'flow_kept__closure': flow_kept__closure, 'flow_kept__iface': flow_kept__iface, 'flow_kept__field': flow_kept__field, 'flow_kept__elem': flow_kept__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
