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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__call(a);
  final Gxflow_null_aware_field__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void flow_null_aware_field__call() {
  p('fixture.dart:34:6 flow_null_aware_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__generic {
  final int _v;
  Gxflow_null_aware_field__generic(this._v);
  int get v {
    p('fixture.dart:44:11 Gxflow_null_aware_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:48:11 Gxflow_null_aware_field__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_field__generic() {
  p('fixture.dart:54:6 flow_null_aware_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__generic(a);
  final Gxflow_null_aware_field__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxflow_null_aware_field__closure {
  final int _v;
  Gxflow_null_aware_field__closure(this._v);
  int get v {
    p('fixture.dart:76:11 Gxflow_null_aware_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:80:11 Gxflow_null_aware_field__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_field__closure() {
  p('fixture.dart:86:6 flow_null_aware_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:89:17 func-lit');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__closure(a);
    final Gxflow_null_aware_field__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_null_aware_field__iface {
  final int _v;
  Gxflow_null_aware_field__iface(this._v);
  int get v {
    p('fixture.dart:106:11 Gxflow_null_aware_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:110:11 Gxflow_null_aware_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:121:7 CtxImplE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__iface(a);
    final Gxflow_null_aware_field__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

void flow_null_aware_field__iface() {
  p('fixture.dart:133:6 flow_null_aware_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_null_aware_field__field {
  final int _v;
  Gxflow_null_aware_field__field(this._v);
  int get v {
    p('fixture.dart:144:11 Gxflow_null_aware_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:148:11 Gxflow_null_aware_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:157:8 CtxBoxE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__field(a);
    final Gxflow_null_aware_field__field? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    this.f = r ?? 0;
  }
}

void flow_null_aware_field__field() {
  p('fixture.dart:169:6 flow_null_aware_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_null_aware_field__elem {
  final int _v;
  Gxflow_null_aware_field__elem(this._v);
  int get v {
    p('fixture.dart:181:11 Gxflow_null_aware_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:185:11 Gxflow_null_aware_field__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:191:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__elem(a);
  final Gxflow_null_aware_field__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void flow_null_aware_field__elem() {
  p('fixture.dart:202:6 flow_null_aware_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxflow_null_aware_cond__call {
  final int _v;
  Gxflow_null_aware_cond__call(this._v);
  int get v {
    p('fixture.dart:213:11 Gxflow_null_aware_cond__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:217:11 Gxflow_null_aware_cond__call.w');
    return _v + _v;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:223:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__call(a);
  final Gxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void flow_null_aware_cond__call() {
  p('fixture.dart:234:6 flow_null_aware_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__generic {
  final int _v;
  Gxflow_null_aware_cond__generic(this._v);
  int get v {
    p('fixture.dart:244:11 Gxflow_null_aware_cond__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:248:11 Gxflow_null_aware_cond__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:254:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:261:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__generic(a);
  final Gxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxflow_null_aware_cond__closure {
  final int _v;
  Gxflow_null_aware_cond__closure(this._v);
  int get v {
    p('fixture.dart:276:11 Gxflow_null_aware_cond__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:280:11 Gxflow_null_aware_cond__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:286:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:289:17 func-lit');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__closure(a);
    final Gxflow_null_aware_cond__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_null_aware_cond__iface {
  final int _v;
  Gxflow_null_aware_cond__iface(this._v);
  int get v {
    p('fixture.dart:306:11 Gxflow_null_aware_cond__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:310:11 Gxflow_null_aware_cond__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:321:7 CtxImplI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__iface(a);
    final Gxflow_null_aware_cond__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

void flow_null_aware_cond__iface() {
  p('fixture.dart:333:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_null_aware_cond__field {
  final int _v;
  Gxflow_null_aware_cond__field(this._v);
  int get v {
    p('fixture.dart:344:11 Gxflow_null_aware_cond__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:348:11 Gxflow_null_aware_cond__field.w');
    return _v + _v;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:357:8 CtxBoxI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__field(a);
    final Gxflow_null_aware_cond__field? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    this.f = r ?? 0;
  }
}

void flow_null_aware_cond__field() {
  p('fixture.dart:369:6 flow_null_aware_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_null_aware_cond__elem {
  final int _v;
  Gxflow_null_aware_cond__elem(this._v);
  int get v {
    p('fixture.dart:381:11 Gxflow_null_aware_cond__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:385:11 Gxflow_null_aware_cond__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:391:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__elem(a);
  final Gxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:402:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:413:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:417:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:423:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__call(a);
  final Gxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:434:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:444:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:448:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:454:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:461:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__generic(a);
  final Gxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:476:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:480:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:486:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:489:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__closure(a);
    final Gxctrl_1__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:506:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:510:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:521:7 CtxImplC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__iface(a);
    final Gxctrl_1__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:533:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:544:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:548:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:557:8 CtxBoxC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__field(a);
    final Gxctrl_1__field? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    this.f = r ?? 0;
  }
}

void ctrl_1__field() {
  p('fixture.dart:569:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxctrl_1__elem {
  final int _v;
  Gxctrl_1__elem(this._v);
  int get v {
    p('fixture.dart:581:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:585:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:591:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__elem(a);
  final Gxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:602:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__call': flow_null_aware_field__call, 'flow_null_aware_field__generic': flow_null_aware_field__generic, 'flow_null_aware_field__closure': flow_null_aware_field__closure, 'flow_null_aware_field__iface': flow_null_aware_field__iface, 'flow_null_aware_field__field': flow_null_aware_field__field, 'flow_null_aware_field__elem': flow_null_aware_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
