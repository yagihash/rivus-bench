import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_null_aware_field__call {
  final int _v;
  Gxflow_null_aware_field__call(this._v);
  int get v {
    p('fixture.dart:16:11 Gxflow_null_aware_field__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:20:11 Gxflow_null_aware_field__call.w');
    return _v + _v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__call(a);
  final Gxflow_null_aware_field__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void flow_null_aware_field__call() {
  p('fixture.dart:37:6 flow_null_aware_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Gxflow_null_aware_field__generic {
  final int _v;
  Gxflow_null_aware_field__generic(this._v);
  int get v {
    p('fixture.dart:46:11 Gxflow_null_aware_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:50:11 Gxflow_null_aware_field__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_field__generic() {
  p('fixture.dart:56:6 flow_null_aware_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__generic(a);
  final Gxflow_null_aware_field__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_field__file {
  final int _v;
  Gxflow_null_aware_field__file(this._v);
  int get v {
    p('fixture.dart:77:11 Gxflow_null_aware_field__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:81:11 Gxflow_null_aware_field__file.w');
    return _v + _v;
  }
}

void flow_null_aware_field__file() {
  p('fixture.dart:87:6 flow_null_aware_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_null_aware_field__pkg() {
  p('fixture.dart:93:6 flow_null_aware_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Gxflow_null_aware_field__closure {
  final int _v;
  Gxflow_null_aware_field__closure(this._v);
  int get v {
    p('fixture.dart:102:11 Gxflow_null_aware_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:106:11 Gxflow_null_aware_field__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_field__closure() {
  p('fixture.dart:112:6 flow_null_aware_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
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
    p('fixture.dart:131:11 Gxflow_null_aware_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:135:11 Gxflow_null_aware_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:146:8 CtxImplE.run');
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
  p('fixture.dart:158:6 flow_null_aware_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Gxflow_null_aware_field__field {
  final int _v;
  Gxflow_null_aware_field__field(this._v);
  int get v {
    p('fixture.dart:168:11 Gxflow_null_aware_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:172:11 Gxflow_null_aware_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_null_aware_field__field() {
  p('fixture.dart:182:6 flow_null_aware_field__field');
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
    p('fixture.dart:200:11 Gxflow_null_aware_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:204:11 Gxflow_null_aware_field__elem.w');
    return _v + _v;
  }
}

void flow_null_aware_field__elem() {
  p('fixture.dart:210:6 flow_null_aware_field__elem');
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
    p('fixture.dart:227:11 Gxflow_null_aware_cond__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:231:11 Gxflow_null_aware_cond__call.w');
    return _v + _v;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:237:6 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__call(a);
  final Gxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void flow_null_aware_cond__call() {
  p('fixture.dart:248:6 flow_null_aware_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Gxflow_null_aware_cond__generic {
  final int _v;
  Gxflow_null_aware_cond__generic(this._v);
  int get v {
    p('fixture.dart:257:11 Gxflow_null_aware_cond__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:261:11 Gxflow_null_aware_cond__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:267:6 flow_null_aware_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:273:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__generic(a);
  final Gxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxflow_null_aware_cond__file {
  final int _v;
  Gxflow_null_aware_cond__file(this._v);
  int get v {
    p('fixture.dart:288:11 Gxflow_null_aware_cond__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:292:11 Gxflow_null_aware_cond__file.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:298:6 flow_null_aware_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:304:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Gxflow_null_aware_cond__closure {
  final int _v;
  Gxflow_null_aware_cond__closure(this._v);
  int get v {
    p('fixture.dart:313:11 Gxflow_null_aware_cond__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:317:11 Gxflow_null_aware_cond__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:323:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:326:17 func-lit');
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
    p('fixture.dart:342:11 Gxflow_null_aware_cond__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:346:11 Gxflow_null_aware_cond__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:357:8 CtxImplI.run');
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
  p('fixture.dart:369:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Gxflow_null_aware_cond__field {
  final int _v;
  Gxflow_null_aware_cond__field(this._v);
  int get v {
    p('fixture.dart:379:11 Gxflow_null_aware_cond__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:383:11 Gxflow_null_aware_cond__field.w');
    return _v + _v;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_null_aware_cond__field() {
  p('fixture.dart:393:6 flow_null_aware_cond__field');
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
    p('fixture.dart:411:11 Gxflow_null_aware_cond__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:415:11 Gxflow_null_aware_cond__elem.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:421:6 flow_null_aware_cond__elem');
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
    p('fixture.dart:438:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:442:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:448:6 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__call(a);
  final Gxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:459:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:468:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:472:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:478:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:484:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__generic(a);
  final Gxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sink(r ?? 0);
}

class Gxctrl_1__file {
  final int _v;
  Gxctrl_1__file(this._v);
  int get v {
    p('fixture.dart:499:11 Gxctrl_1__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:503:11 Gxctrl_1__file.w');
    return _v + _v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:509:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:515:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:524:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:528:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:534:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:537:17 func-lit');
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
    p('fixture.dart:553:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:557:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:568:8 CtxImplC.run');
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
  p('fixture.dart:580:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:590:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:594:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:604:6 ctrl_1__field');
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
    p('fixture.dart:622:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:626:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:632:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__call': flow_null_aware_field__call, 'flow_null_aware_field__generic': flow_null_aware_field__generic, 'flow_null_aware_field__file': flow_null_aware_field__file, 'flow_null_aware_field__pkg': flow_null_aware_field__pkg, 'flow_null_aware_field__closure': flow_null_aware_field__closure, 'flow_null_aware_field__iface': flow_null_aware_field__iface, 'flow_null_aware_field__field': flow_null_aware_field__field, 'flow_null_aware_field__elem': flow_null_aware_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
