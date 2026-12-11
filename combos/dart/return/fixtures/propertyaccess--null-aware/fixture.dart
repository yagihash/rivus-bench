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

int ctxCallE(int ctxSrc) {
  p('fixture.dart:26:5 ctxCallE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__call(a);
  final Gxflow_null_aware_field__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void flow_null_aware_field__call() {
  p('fixture.dart:37:6 flow_null_aware_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__generic {
  final int _v;
  Gxflow_null_aware_field__generic(this._v);
  int get v {
    p('fixture.dart:47:11 Gxflow_null_aware_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:51:11 Gxflow_null_aware_field__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_field__generic() {
  p('fixture.dart:57:6 flow_null_aware_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:64:5 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__generic(a);
  final Gxflow_null_aware_field__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxflow_null_aware_field__file {
  final int _v;
  Gxflow_null_aware_field__file(this._v);
  int get v {
    p('fixture.dart:79:11 Gxflow_null_aware_field__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:83:11 Gxflow_null_aware_field__file.w');
    return _v + _v;
  }
}

void flow_null_aware_field__file() {
  p('fixture.dart:89:6 flow_null_aware_field__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_null_aware_field__pkg() {
  p('fixture.dart:96:6 flow_null_aware_field__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_field__closure {
  final int _v;
  Gxflow_null_aware_field__closure(this._v);
  int get v {
    p('fixture.dart:106:11 Gxflow_null_aware_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:110:11 Gxflow_null_aware_field__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_field__closure() {
  p('fixture.dart:116:6 flow_null_aware_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:119:17 func-lit');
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
    p('fixture.dart:136:11 Gxflow_null_aware_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:140:11 Gxflow_null_aware_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:151:7 CtxImplE.run');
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
  p('fixture.dart:163:6 flow_null_aware_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_null_aware_field__field {
  final int _v;
  Gxflow_null_aware_field__field(this._v);
  int get v {
    p('fixture.dart:174:11 Gxflow_null_aware_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:178:11 Gxflow_null_aware_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:187:8 CtxBoxE.run');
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
  p('fixture.dart:199:6 flow_null_aware_field__field');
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
    p('fixture.dart:211:11 Gxflow_null_aware_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:215:11 Gxflow_null_aware_field__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:221:11 ctxElemE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Gxflow_null_aware_field__elem(a);
  final Gxflow_null_aware_field__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void flow_null_aware_field__elem() {
  p('fixture.dart:232:6 flow_null_aware_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxflow_null_aware_cond__call {
  final int _v;
  Gxflow_null_aware_cond__call(this._v);
  int get v {
    p('fixture.dart:243:11 Gxflow_null_aware_cond__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:247:11 Gxflow_null_aware_cond__call.w');
    return _v + _v;
  }
}

int ctxCallI(int ctxSrc) {
  p('fixture.dart:253:5 ctxCallI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__call(a);
  final Gxflow_null_aware_cond__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void flow_null_aware_cond__call() {
  p('fixture.dart:264:6 flow_null_aware_cond__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__generic {
  final int _v;
  Gxflow_null_aware_cond__generic(this._v);
  int get v {
    p('fixture.dart:274:11 Gxflow_null_aware_cond__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:278:11 Gxflow_null_aware_cond__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__generic() {
  p('fixture.dart:284:6 flow_null_aware_cond__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:291:5 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__generic(a);
  final Gxflow_null_aware_cond__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxflow_null_aware_cond__file {
  final int _v;
  Gxflow_null_aware_cond__file(this._v);
  int get v {
    p('fixture.dart:306:11 Gxflow_null_aware_cond__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:310:11 Gxflow_null_aware_cond__file.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__file() {
  p('fixture.dart:316:6 flow_null_aware_cond__file');
  final ctxS = source();
  final ctxR = ctxFileI(ctxS);
  sink(ctxR);
}

void flow_null_aware_cond__pkg() {
  p('fixture.dart:323:6 flow_null_aware_cond__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgI(ctxS);
  sink(ctxR);
}

class Gxflow_null_aware_cond__closure {
  final int _v;
  Gxflow_null_aware_cond__closure(this._v);
  int get v {
    p('fixture.dart:333:11 Gxflow_null_aware_cond__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:337:11 Gxflow_null_aware_cond__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_cond__closure() {
  p('fixture.dart:343:6 flow_null_aware_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:346:17 func-lit');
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
    p('fixture.dart:363:11 Gxflow_null_aware_cond__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:367:11 Gxflow_null_aware_cond__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:378:7 CtxImplI.run');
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
  p('fixture.dart:390:6 flow_null_aware_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_null_aware_cond__field {
  final int _v;
  Gxflow_null_aware_cond__field(this._v);
  int get v {
    p('fixture.dart:401:11 Gxflow_null_aware_cond__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:405:11 Gxflow_null_aware_cond__field.w');
    return _v + _v;
  }
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:414:8 CtxBoxI.run');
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
  p('fixture.dart:426:6 flow_null_aware_cond__field');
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
    p('fixture.dart:438:11 Gxflow_null_aware_cond__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:442:11 Gxflow_null_aware_cond__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:448:11 ctxElemI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Gxflow_null_aware_cond__elem(a);
  final Gxflow_null_aware_cond__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void flow_null_aware_cond__elem() {
  p('fixture.dart:459:6 flow_null_aware_cond__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:470:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:474:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:480:5 ctxCallC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__call(a);
  final Gxctrl_1__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

void ctrl_1__call() {
  p('fixture.dart:491:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:501:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:505:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:511:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:518:5 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__generic(a);
  final Gxctrl_1__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return r ?? 0;
}

class Gxctrl_1__file {
  final int _v;
  Gxctrl_1__file(this._v);
  int get v {
    p('fixture.dart:533:11 Gxctrl_1__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:537:11 Gxctrl_1__file.w');
    return _v + _v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:543:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:550:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:560:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:564:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:570:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:573:17 func-lit');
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
    p('fixture.dart:590:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:594:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:605:7 CtxImplC.run');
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
  p('fixture.dart:617:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:628:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:632:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:641:8 CtxBoxC.run');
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
  p('fixture.dart:653:6 ctrl_1__field');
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
    p('fixture.dart:665:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:669:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:675:11 ctxElemC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Gxctrl_1__elem(a);
  final Gxctrl_1__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  return <int>[r ?? 0];
}

void ctrl_1__elem() {
  p('fixture.dart:686:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxflow_null_aware_field__mixin {
  final int _v;
  Gxflow_null_aware_field__mixin(this._v);
  int get v {
    p('fixture.dart:697:11 Gxflow_null_aware_field__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:701:11 Gxflow_null_aware_field__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:708:7 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__mixin(a);
    final Gxflow_null_aware_field__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

class CtxHostE with CtxMixinE {}

void flow_null_aware_field__mixin() {
  p('fixture.dart:722:6 flow_null_aware_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Gxflow_null_aware_cond__mixin {
  final int _v;
  Gxflow_null_aware_cond__mixin(this._v);
  int get v {
    p('fixture.dart:733:11 Gxflow_null_aware_cond__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:737:11 Gxflow_null_aware_cond__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinI {
  int run(int ctxSrc) {
    p('fixture.dart:744:7 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__mixin(a);
    final Gxflow_null_aware_cond__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:758:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__mixin {
  final int _v;
  Gxctrl_1__mixin(this._v);
  int get v {
    p('fixture.dart:769:11 Gxctrl_1__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:773:11 Gxctrl_1__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:780:7 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__mixin(a);
    final Gxctrl_1__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    return r ?? 0;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:794:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__call': flow_null_aware_field__call, 'flow_null_aware_field__generic': flow_null_aware_field__generic, 'flow_null_aware_field__file': flow_null_aware_field__file, 'flow_null_aware_field__pkg': flow_null_aware_field__pkg, 'flow_null_aware_field__closure': flow_null_aware_field__closure, 'flow_null_aware_field__iface': flow_null_aware_field__iface, 'flow_null_aware_field__field': flow_null_aware_field__field, 'flow_null_aware_field__elem': flow_null_aware_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_null_aware_field__mixin': flow_null_aware_field__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
