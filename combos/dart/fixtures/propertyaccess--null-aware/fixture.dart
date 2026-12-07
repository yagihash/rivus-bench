import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field__call {
  final int _v;
  Gxflow_null_aware_field__call(this._v);
  int get v {
    p('fixture.dart:13:11 Gxflow_null_aware_field__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:17:11 Gxflow_null_aware_field__call.w');
    return _v + _v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:23:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__call(a);
  final Gxflow_null_aware_field__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void flow_null_aware_field__call() {
  p('fixture.dart:34:6 flow_null_aware_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Gxflow_null_aware_field__generic {
  final int _v;
  Gxflow_null_aware_field__generic(this._v);
  int get v {
    p('fixture.dart:43:11 Gxflow_null_aware_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:47:11 Gxflow_null_aware_field__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_field__generic() {
  p('fixture.dart:53:6 flow_null_aware_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__generic(a);
  final Gxflow_null_aware_field__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field__closure {
  final int _v;
  Gxflow_null_aware_field__closure(this._v);
  int get v {
    p('fixture.dart:74:11 Gxflow_null_aware_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:78:11 Gxflow_null_aware_field__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_field__closure() {
  p('fixture.dart:84:6 flow_null_aware_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__closure(a);
    final Gxflow_null_aware_field__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  };
  ctxCl();
}

class Gxflow_null_aware_field__iface {
  final int _v;
  Gxflow_null_aware_field__iface(this._v);
  int get v {
    p('fixture.dart:103:11 Gxflow_null_aware_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:107:11 Gxflow_null_aware_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:118:8 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__iface(a);
    final Gxflow_null_aware_field__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

void flow_null_aware_field__iface() {
  p('fixture.dart:130:6 flow_null_aware_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Gxflow_null_aware_field__field {
  final int _v;
  Gxflow_null_aware_field__field(this._v);
  int get v {
    p('fixture.dart:140:11 Gxflow_null_aware_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:144:11 Gxflow_null_aware_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_null_aware_field__field() {
  p('fixture.dart:154:6 flow_null_aware_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__field(a);
  final Gxflow_null_aware_field__field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field__elem {
  final int _v;
  Gxflow_null_aware_field__elem(this._v);
  int get v {
    p('fixture.dart:172:11 Gxflow_null_aware_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:176:11 Gxflow_null_aware_field__elem.w');
    return _v + _v;
  }
}

void flow_null_aware_field__elem() {
  p('fixture.dart:182:6 flow_null_aware_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__elem(a);
  final Gxflow_null_aware_field__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__call {
  final int _v;
  Gxflow_null_aware_cond__call(this._v);
  int get v {
    p('fixture.dart:199:11 Gxflow_null_aware_cond__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:203:11 Gxflow_null_aware_cond__call.w');
    return _v + _v;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:209:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__call(a);
  final Gxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void flow_null_aware_cond__call() {
  p('fixture.dart:220:6 flow_null_aware_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Gxflow_null_aware_cond__generic {
  final int _v;
  Gxflow_null_aware_cond__generic(this._v);
  int get v {
    p('fixture.dart:229:11 Gxflow_null_aware_cond__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:233:11 Gxflow_null_aware_cond__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:239:6 flow_null_aware_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:245:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__generic(a);
  final Gxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__closure {
  final int _v;
  Gxflow_null_aware_cond__closure(this._v);
  int get v {
    p('fixture.dart:260:11 Gxflow_null_aware_cond__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:264:11 Gxflow_null_aware_cond__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:270:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:273:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__closure(a);
    final Gxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  };
  ctxCl();
}

class Gxflow_null_aware_cond__iface {
  final int _v;
  Gxflow_null_aware_cond__iface(this._v);
  int get v {
    p('fixture.dart:289:11 Gxflow_null_aware_cond__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:293:11 Gxflow_null_aware_cond__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:304:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__iface(a);
    final Gxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:316:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Gxflow_null_aware_cond__field {
  final int _v;
  Gxflow_null_aware_cond__field(this._v);
  int get v {
    p('fixture.dart:326:11 Gxflow_null_aware_cond__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:330:11 Gxflow_null_aware_cond__field.w');
    return _v + _v;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_null_aware_cond__field() {
  p('fixture.dart:340:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__field(a);
  final Gxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__elem {
  final int _v;
  Gxflow_null_aware_cond__elem(this._v);
  int get v {
    p('fixture.dart:358:11 Gxflow_null_aware_cond__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:362:11 Gxflow_null_aware_cond__elem.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:368:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__elem(a);
  final Gxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:385:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:389:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:395:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__call(a);
  final Gxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:406:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:415:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:419:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:425:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:431:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__generic(a);
  final Gxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:446:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:450:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:456:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:459:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__closure(a);
    final Gxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  };
  ctxCl();
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:475:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:479:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:490:8 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__iface(a);
    final Gxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:502:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:512:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:516:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:526:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__field(a);
  final Gxctrl_1__field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__elem {
  final int _v;
  Gxctrl_1__elem(this._v);
  int get v {
    p('fixture.dart:544:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:548:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:554:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__elem(a);
  final Gxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__call': flow_null_aware_field__call, 'flow_null_aware_field__generic': flow_null_aware_field__generic, 'flow_null_aware_field__closure': flow_null_aware_field__closure, 'flow_null_aware_field__iface': flow_null_aware_field__iface, 'flow_null_aware_field__field': flow_null_aware_field__field, 'flow_null_aware_field__elem': flow_null_aware_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
