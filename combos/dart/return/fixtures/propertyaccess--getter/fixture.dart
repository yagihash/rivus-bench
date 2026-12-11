import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__call {
  final int _v;
  Gxflow_getter_field__call(this._v);
  int get v {
    p('fixture.dart:16:11 Gxflow_getter_field__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:20:11 Gxflow_getter_field__call.w');
    return _v + _v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:26:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call(a).v;
  final y = Gxflow_getter_field__call(b).w;
  return x + y;
}

void flow_getter_field__call() {
  p('fixture.dart:36:6 flow_getter_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__generic {
  final int _v;
  Gxflow_getter_field__generic(this._v);
  int get v {
    p('fixture.dart:46:11 Gxflow_getter_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:50:11 Gxflow_getter_field__generic.w');
    return _v + _v;
  }
}

void flow_getter_field__generic() {
  p('fixture.dart:56:6 flow_getter_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:63:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic(a).v;
  final y = Gxflow_getter_field__generic(b).w;
  return x + y;
}

class Gxflow_getter_field__file {
  final int _v;
  Gxflow_getter_field__file(this._v);
  int get v {
    p('fixture.dart:77:11 Gxflow_getter_field__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:81:11 Gxflow_getter_field__file.w');
    return _v + _v;
  }
}

void flow_getter_field__file() {
  p('fixture.dart:87:6 flow_getter_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_getter_field__pkg() {
  p('fixture.dart:94:6 flow_getter_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__closure {
  final int _v;
  Gxflow_getter_field__closure(this._v);
  int get v {
    p('fixture.dart:104:11 Gxflow_getter_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:108:11 Gxflow_getter_field__closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure() {
  p('fixture.dart:114:6 flow_getter_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:117:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure(a).v;
    final y = Gxflow_getter_field__closure(b).w;
    return x + y;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__iface {
  final int _v;
  Gxflow_getter_field__iface(this._v);
  int get v {
    p('fixture.dart:133:11 Gxflow_getter_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:137:11 Gxflow_getter_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:148:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface(a).v;
    final y = Gxflow_getter_field__iface(b).w;
    return x + y;
  }
}

void flow_getter_field__iface() {
  p('fixture.dart:159:6 flow_getter_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__field {
  final int _v;
  Gxflow_getter_field__field(this._v);
  int get v {
    p('fixture.dart:170:11 Gxflow_getter_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:174:11 Gxflow_getter_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:183:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__field(a).v;
    final y = Gxflow_getter_field__field(b).w;
    this.f = x + y;
  }
}

void flow_getter_field__field() {
  p('fixture.dart:194:6 flow_getter_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_getter_field__elem {
  final int _v;
  Gxflow_getter_field__elem(this._v);
  int get v {
    p('fixture.dart:206:11 Gxflow_getter_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:210:11 Gxflow_getter_field__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:216:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__elem(a).v;
  final y = Gxflow_getter_field__elem(b).w;
  return <int>[x + y];
}

void flow_getter_field__elem() {
  p('fixture.dart:226:6 flow_getter_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:237:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:241:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:247:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call(a).v;
  final y = Gxctrl_1__call(b).w;
  return x + y;
}

void ctrl_1__call() {
  p('fixture.dart:257:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:267:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:271:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:277:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:284:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic(a).v;
  final y = Gxctrl_1__generic(b).w;
  return x + y;
}

class Gxctrl_1__file {
  final int _v;
  Gxctrl_1__file(this._v);
  int get v {
    p('fixture.dart:298:11 Gxctrl_1__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:302:11 Gxctrl_1__file.w');
    return _v + _v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:308:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:315:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:325:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:329:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:335:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:338:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure(a).v;
    final y = Gxctrl_1__closure(b).w;
    return x + y;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:354:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:358:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:369:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface(a).v;
    final y = Gxctrl_1__iface(b).w;
    return x + y;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:380:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:391:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:395:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:404:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__field(a).v;
    final y = Gxctrl_1__field(b).w;
    this.f = x + y;
  }
}

void ctrl_1__field() {
  p('fixture.dart:415:6 ctrl_1__field');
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
    p('fixture.dart:427:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:431:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:437:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__elem(a).v;
  final y = Gxctrl_1__elem(b).w;
  return <int>[x + y];
}

void ctrl_1__elem() {
  p('fixture.dart:447:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxflow_getter_field__mixin {
  final int _v;
  Gxflow_getter_field__mixin(this._v);
  int get v {
    p('fixture.dart:458:11 Gxflow_getter_field__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:462:11 Gxflow_getter_field__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:469:7 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__mixin(a).v;
    final y = Gxflow_getter_field__mixin(b).w;
    return x + y;
  }
}

class CtxHostE with CtxMixinE {}

void flow_getter_field__mixin() {
  p('fixture.dart:482:6 flow_getter_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__mixin {
  final int _v;
  Gxctrl_1__mixin(this._v);
  int get v {
    p('fixture.dart:493:11 Gxctrl_1__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:497:11 Gxctrl_1__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:504:7 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__mixin(a).v;
    final y = Gxctrl_1__mixin(b).w;
    return x + y;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:517:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call': flow_getter_field__call, 'flow_getter_field__generic': flow_getter_field__generic, 'flow_getter_field__file': flow_getter_field__file, 'flow_getter_field__pkg': flow_getter_field__pkg, 'flow_getter_field__closure': flow_getter_field__closure, 'flow_getter_field__iface': flow_getter_field__iface, 'flow_getter_field__field': flow_getter_field__field, 'flow_getter_field__elem': flow_getter_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_getter_field__mixin': flow_getter_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
