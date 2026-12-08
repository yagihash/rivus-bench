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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void flow_kept__call() {
  p('fixture.dart:35:6 flow_kept__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Fnflow_kept__generic {
  int? _n;
  int? get n {
    p('fixture.dart:44:12 Fnflow_kept__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:48:7 Fnflow_kept__generic.n');
    _n = x;
  }
}

void flow_kept__generic() {
  p('fixture.dart:54:6 flow_kept__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnflow_kept__closure {
  int? _n;
  int? get n {
    p('fixture.dart:77:12 Fnflow_kept__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:81:7 Fnflow_kept__closure.n');
    _n = x;
  }
}

void flow_kept__closure() {
  p('fixture.dart:87:6 flow_kept__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:90:17 func-lit');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnflow_kept__iface {
  int? _n;
  int? get n {
    p('fixture.dart:108:12 Fnflow_kept__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:112:7 Fnflow_kept__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:123:7 CtxImplE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void flow_kept__iface() {
  p('fixture.dart:137:6 flow_kept__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnflow_kept__field {
  int? _n;
  int? get n {
    p('fixture.dart:147:12 Fnflow_kept__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:151:7 Fnflow_kept__field.n');
    _n = x;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:160:8 CtxBoxE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void flow_kept__field() {
  p('fixture.dart:174:6 flow_kept__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnflow_kept__elem {
  int? _n;
  int? get n {
    p('fixture.dart:185:12 Fnflow_kept__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:189:7 Fnflow_kept__elem.n');
    _n = x;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:195:11 ctxElemE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void flow_kept__elem() {
  p('fixture.dart:208:6 flow_kept__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fnflow_cond__call {
  int? _n;
  int? get n {
    p('fixture.dart:218:12 Fnflow_cond__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:222:7 Fnflow_cond__call.n');
    _n = x;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:228:5 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void flow_cond__call() {
  p('fixture.dart:241:6 flow_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Fnflow_cond__generic {
  int? _n;
  int? get n {
    p('fixture.dart:250:12 Fnflow_cond__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:254:7 Fnflow_cond__generic.n');
    _n = x;
  }
}

void flow_cond__generic() {
  p('fixture.dart:260:6 flow_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:267:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnflow_cond__closure {
  int? _n;
  int? get n {
    p('fixture.dart:283:12 Fnflow_cond__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:287:7 Fnflow_cond__closure.n');
    _n = x;
  }
}

void flow_cond__closure() {
  p('fixture.dart:293:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:296:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnflow_cond__iface {
  int? _n;
  int? get n {
    p('fixture.dart:314:12 Fnflow_cond__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:318:7 Fnflow_cond__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:329:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void flow_cond__iface() {
  p('fixture.dart:343:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnflow_cond__field {
  int? _n;
  int? get n {
    p('fixture.dart:353:12 Fnflow_cond__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:357:7 Fnflow_cond__field.n');
    _n = x;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:366:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void flow_cond__field() {
  p('fixture.dart:380:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnflow_cond__elem {
  int? _n;
  int? get n {
    p('fixture.dart:391:12 Fnflow_cond__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:395:7 Fnflow_cond__elem.n');
    _n = x;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:401:11 ctxElemI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void flow_cond__elem() {
  p('fixture.dart:414:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Fnctrl_1__call {
  int? _n;
  int? get n {
    p('fixture.dart:424:12 Fnctrl_1__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:428:7 Fnctrl_1__call.n');
    _n = x;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:434:5 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:447:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Fnctrl_1__generic {
  int? _n;
  int? get n {
    p('fixture.dart:456:12 Fnctrl_1__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:460:7 Fnctrl_1__generic.n');
    _n = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:466:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:473:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return o.n ?? 0;
}

class Fnctrl_1__closure {
  int? _n;
  int? get n {
    p('fixture.dart:489:12 Fnctrl_1__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:493:7 Fnctrl_1__closure.n');
    _n = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:499:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:502:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Fnctrl_1__iface {
  int? _n;
  int? get n {
    p('fixture.dart:520:12 Fnctrl_1__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:524:7 Fnctrl_1__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:535:7 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    return o.n ?? 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:549:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Fnctrl_1__field {
  int? _n;
  int? get n {
    p('fixture.dart:559:12 Fnctrl_1__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:563:7 Fnctrl_1__field.n');
    _n = x;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:572:8 CtxBoxC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__field();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    this.f = o.n ?? 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:586:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Fnctrl_1__elem {
  int? _n;
  int? get n {
    p('fixture.dart:597:12 Fnctrl_1__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:601:7 Fnctrl_1__elem.n');
    _n = x;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:607:11 ctxElemC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  return <int>[o.n ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:620:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__call': flow_kept__call, 'flow_kept__generic': flow_kept__generic, 'flow_kept__closure': flow_kept__closure, 'flow_kept__iface': flow_kept__iface, 'flow_kept__field': flow_kept__field, 'flow_kept__elem': flow_kept__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
