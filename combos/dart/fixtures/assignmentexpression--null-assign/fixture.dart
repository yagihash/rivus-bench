import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__call {
  int? _n;
  int? get n {
    p('fixture.dart:15:12 Fnflow_kept__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:19:7 Fnflow_kept__call.n');
    _n = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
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
  p('fixture.dart:38:6 flow_kept__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fnflow_kept__generic {
  int? _n;
  int? get n {
    p('fixture.dart:46:12 Fnflow_kept__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:50:7 Fnflow_kept__generic.n');
    _n = x;
  }
}

void flow_kept__generic() {
  p('fixture.dart:56:6 flow_kept__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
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

class Fnflow_kept__file {
  int? _n;
  int? get n {
    p('fixture.dart:78:12 Fnflow_kept__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:82:7 Fnflow_kept__file.n');
    _n = x;
  }
}

void flow_kept__file() {
  p('fixture.dart:88:6 flow_kept__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_kept__pkg() {
  p('fixture.dart:94:6 flow_kept__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fnflow_kept__closure {
  int? _n;
  int? get n {
    p('fixture.dart:102:12 Fnflow_kept__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:106:7 Fnflow_kept__closure.n');
    _n = x;
  }
}

void flow_kept__closure() {
  p('fixture.dart:112:6 flow_kept__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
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
    p('fixture.dart:132:12 Fnflow_kept__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:136:7 Fnflow_kept__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:147:8 CtxImplE.run');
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
  p('fixture.dart:161:6 flow_kept__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fnflow_kept__field {
  int? _n;
  int? get n {
    p('fixture.dart:170:12 Fnflow_kept__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:174:7 Fnflow_kept__field.n');
    _n = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_kept__field() {
  p('fixture.dart:184:6 flow_kept__field');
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
    p('fixture.dart:203:12 Fnflow_kept__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:207:7 Fnflow_kept__elem.n');
    _n = x;
  }
}

void flow_kept__elem() {
  p('fixture.dart:213:6 flow_kept__elem');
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
    p('fixture.dart:231:12 Fnflow_cond__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:235:7 Fnflow_cond__call.n');
    _n = x;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:241:6 ctxCallI');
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
  p('fixture.dart:254:6 flow_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fnflow_cond__generic {
  int? _n;
  int? get n {
    p('fixture.dart:262:12 Fnflow_cond__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:266:7 Fnflow_cond__generic.n');
    _n = x;
  }
}

void flow_cond__generic() {
  p('fixture.dart:272:6 flow_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:278:6 ctxGenI');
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

class Fnflow_cond__file {
  int? _n;
  int? get n {
    p('fixture.dart:294:12 Fnflow_cond__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:298:7 Fnflow_cond__file.n');
    _n = x;
  }
}

void flow_cond__file() {
  p('fixture.dart:304:6 flow_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_cond__pkg() {
  p('fixture.dart:310:6 flow_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Fnflow_cond__closure {
  int? _n;
  int? get n {
    p('fixture.dart:318:12 Fnflow_cond__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:322:7 Fnflow_cond__closure.n');
    _n = x;
  }
}

void flow_cond__closure() {
  p('fixture.dart:328:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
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
    p('fixture.dart:348:12 Fnflow_cond__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:352:7 Fnflow_cond__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:363:8 CtxImplI.run');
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
  p('fixture.dart:377:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fnflow_cond__field {
  int? _n;
  int? get n {
    p('fixture.dart:386:12 Fnflow_cond__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:390:7 Fnflow_cond__field.n');
    _n = x;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_cond__field() {
  p('fixture.dart:400:6 flow_cond__field');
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
    p('fixture.dart:419:12 Fnflow_cond__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:423:7 Fnflow_cond__elem.n');
    _n = x;
  }
}

void flow_cond__elem() {
  p('fixture.dart:429:6 flow_cond__elem');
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
    p('fixture.dart:447:12 Fnctrl_1__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:451:7 Fnctrl_1__call.n');
    _n = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:457:6 ctxCallC');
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
  p('fixture.dart:470:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fnctrl_1__generic {
  int? _n;
  int? get n {
    p('fixture.dart:478:12 Fnctrl_1__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:482:7 Fnctrl_1__generic.n');
    _n = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:488:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:494:6 ctxGenC');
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

class Fnctrl_1__file {
  int? _n;
  int? get n {
    p('fixture.dart:510:12 Fnctrl_1__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:514:7 Fnctrl_1__file.n');
    _n = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:520:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:526:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fnctrl_1__closure {
  int? _n;
  int? get n {
    p('fixture.dart:534:12 Fnctrl_1__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:538:7 Fnctrl_1__closure.n');
    _n = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:544:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:547:17 func-lit');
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
    p('fixture.dart:564:12 Fnctrl_1__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:568:7 Fnctrl_1__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:579:8 CtxImplC.run');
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
  p('fixture.dart:593:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fnctrl_1__field {
  int? _n;
  int? get n {
    p('fixture.dart:602:12 Fnctrl_1__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:606:7 Fnctrl_1__field.n');
    _n = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:616:6 ctrl_1__field');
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
    p('fixture.dart:635:12 Fnctrl_1__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:639:7 Fnctrl_1__elem.n');
    _n = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:645:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_kept__call': flow_kept__call, 'flow_kept__generic': flow_kept__generic, 'flow_kept__file': flow_kept__file, 'flow_kept__pkg': flow_kept__pkg, 'flow_kept__closure': flow_kept__closure, 'flow_kept__iface': flow_kept__iface, 'flow_kept__field': flow_kept__field, 'flow_kept__elem': flow_kept__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__file': flow_cond__file, 'flow_cond__pkg': flow_cond__pkg, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
