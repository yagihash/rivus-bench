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

class Gxflow_null_aware_field_string__call {
  final String _v;
  Gxflow_null_aware_field_string__call(this._v);
  String get v {
    p('fixture.dart:649:14 Gxflow_null_aware_field_string__call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:653:14 Gxflow_null_aware_field_string__call.w');
    return _v + _v;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:659:6 ctxCallSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__call(a);
  final Gxflow_null_aware_field_string__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

void flow_null_aware_field_string__call() {
  p('fixture.dart:670:6 flow_null_aware_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Gxflow_null_aware_field_string__generic {
  final String _v;
  Gxflow_null_aware_field_string__generic(this._v);
  String get v {
    p('fixture.dart:679:14 Gxflow_null_aware_field_string__generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:683:14 Gxflow_null_aware_field_string__generic.w');
    return _v + _v;
  }
}

void flow_null_aware_field_string__generic() {
  p('fixture.dart:689:6 flow_null_aware_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:695:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__generic(a);
  final Gxflow_null_aware_field_string__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxflow_null_aware_field_string__file {
  final String _v;
  Gxflow_null_aware_field_string__file(this._v);
  String get v {
    p('fixture.dart:710:14 Gxflow_null_aware_field_string__file.v');
    return _v;
  }
  String get w {
    p('fixture.dart:714:14 Gxflow_null_aware_field_string__file.w');
    return _v + _v;
  }
}

void flow_null_aware_field_string__file() {
  p('fixture.dart:720:6 flow_null_aware_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_null_aware_field_string__pkg() {
  p('fixture.dart:726:6 flow_null_aware_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Gxflow_null_aware_field_string__closure {
  final String _v;
  Gxflow_null_aware_field_string__closure(this._v);
  String get v {
    p('fixture.dart:735:14 Gxflow_null_aware_field_string__closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:739:14 Gxflow_null_aware_field_string__closure.w');
    return _v + _v;
  }
}

void flow_null_aware_field_string__closure() {
  p('fixture.dart:745:6 flow_null_aware_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:748:17 func-lit');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__closure(a);
    final Gxflow_null_aware_field_string__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  };
  ctxCl();
}

class Gxflow_null_aware_field_string__iface {
  final String _v;
  Gxflow_null_aware_field_string__iface(this._v);
  String get v {
    p('fixture.dart:764:14 Gxflow_null_aware_field_string__iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:768:14 Gxflow_null_aware_field_string__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:779:8 CtxImplSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__iface(a);
    final Gxflow_null_aware_field_string__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

void flow_null_aware_field_string__iface() {
  p('fixture.dart:791:6 flow_null_aware_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Gxflow_null_aware_field_string__field {
  final String _v;
  Gxflow_null_aware_field_string__field(this._v);
  String get v {
    p('fixture.dart:801:14 Gxflow_null_aware_field_string__field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:805:14 Gxflow_null_aware_field_string__field.w');
    return _v + _v;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_null_aware_field_string__field() {
  p('fixture.dart:815:6 flow_null_aware_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__field(a);
  final Gxflow_null_aware_field_string__field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxflow_null_aware_field_string__elem {
  final String _v;
  Gxflow_null_aware_field_string__elem(this._v);
  String get v {
    p('fixture.dart:833:14 Gxflow_null_aware_field_string__elem.v');
    return _v;
  }
  String get w {
    p('fixture.dart:837:14 Gxflow_null_aware_field_string__elem.w');
    return _v + _v;
  }
}

void flow_null_aware_field_string__elem() {
  p('fixture.dart:843:6 flow_null_aware_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final base = Gxflow_null_aware_field_string__elem(a);
  final Gxflow_null_aware_field_string__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_2__call {
  final String _v;
  Gxctrl_2__call(this._v);
  String get v {
    p('fixture.dart:860:14 Gxctrl_2__call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:864:14 Gxctrl_2__call.w');
    return _v + _v;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:870:6 ctxCallSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__call(a);
  final Gxctrl_2__call? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

void ctrl_2__call() {
  p('fixture.dart:881:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Gxctrl_2__generic {
  final String _v;
  Gxctrl_2__generic(this._v);
  String get v {
    p('fixture.dart:890:14 Gxctrl_2__generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:894:14 Gxctrl_2__generic.w');
    return _v + _v;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:900:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:906:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__generic(a);
  final Gxctrl_2__generic? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_2__file {
  final String _v;
  Gxctrl_2__file(this._v);
  String get v {
    p('fixture.dart:921:14 Gxctrl_2__file.v');
    return _v;
  }
  String get w {
    p('fixture.dart:925:14 Gxctrl_2__file.w');
    return _v + _v;
  }
}

void ctrl_2__file() {
  p('fixture.dart:931:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:937:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Gxctrl_2__closure {
  final String _v;
  Gxctrl_2__closure(this._v);
  String get v {
    p('fixture.dart:946:14 Gxctrl_2__closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:950:14 Gxctrl_2__closure.w');
    return _v + _v;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:956:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:959:17 func-lit');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__closure(a);
    final Gxctrl_2__closure? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  };
  ctxCl();
}

class Gxctrl_2__iface {
  final String _v;
  Gxctrl_2__iface(this._v);
  String get v {
    p('fixture.dart:975:14 Gxctrl_2__iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:979:14 Gxctrl_2__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:990:8 CtxImplSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__iface(a);
    final Gxctrl_2__iface? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1002:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Gxctrl_2__field {
  final String _v;
  Gxctrl_2__field(this._v);
  String get v {
    p('fixture.dart:1012:14 Gxctrl_2__field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1016:14 Gxctrl_2__field.w');
    return _v + _v;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1026:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__field(a);
  final Gxctrl_2__field? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxctrl_2__elem {
  final String _v;
  Gxctrl_2__elem(this._v);
  String get v {
    p('fixture.dart:1044:14 Gxctrl_2__elem.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1048:14 Gxctrl_2__elem.w');
    return _v + _v;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1054:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final base = Gxctrl_2__elem(a);
  final Gxctrl_2__elem? o = c >= 0 && d() ? base : null;
  final r = o?.v;
  sinkString(r ?? "");
}

class Gxflow_null_aware_field__mixin {
  final int _v;
  Gxflow_null_aware_field__mixin(this._v);
  int get v {
    p('fixture.dart:1071:11 Gxflow_null_aware_field__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1075:11 Gxflow_null_aware_field__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1082:8 CtxMixinE.run');
    final c = 20;
    final u = 30;
    final a = ctxSrc;
    final base = Gxflow_null_aware_field__mixin(a);
    final Gxflow_null_aware_field__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class CtxHostE with CtxMixinE {}

void flow_null_aware_field__mixin() {
  p('fixture.dart:1096:6 flow_null_aware_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Gxflow_null_aware_cond__mixin {
  final int _v;
  Gxflow_null_aware_cond__mixin(this._v);
  int get v {
    p('fixture.dart:1106:11 Gxflow_null_aware_cond__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1110:11 Gxflow_null_aware_cond__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:1117:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 30;
    final a = 10;
    final base = Gxflow_null_aware_cond__mixin(a);
    final Gxflow_null_aware_cond__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_null_aware_cond__mixin() {
  p('fixture.dart:1131:6 flow_null_aware_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Gxctrl_1__mixin {
  final int _v;
  Gxctrl_1__mixin(this._v);
  int get v {
    p('fixture.dart:1141:11 Gxctrl_1__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:1145:11 Gxctrl_1__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1152:8 CtxMixinC.run');
    final c = 20;
    final u = ctxSrc;
    final a = 10;
    final base = Gxctrl_1__mixin(a);
    final Gxctrl_1__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sink(r ?? 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1166:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Gxflow_null_aware_field_string__mixin {
  final String _v;
  Gxflow_null_aware_field_string__mixin(this._v);
  String get v {
    p('fixture.dart:1176:14 Gxflow_null_aware_field_string__mixin.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1180:14 Gxflow_null_aware_field_string__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1187:8 CtxMixinSE.run');
    final c = 20;
    final u = "c30";
    final a = ctxSrc;
    final base = Gxflow_null_aware_field_string__mixin(a);
    final Gxflow_null_aware_field_string__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_null_aware_field_string__mixin() {
  p('fixture.dart:1201:6 flow_null_aware_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Gxctrl_2__mixin {
  final String _v;
  Gxctrl_2__mixin(this._v);
  String get v {
    p('fixture.dart:1211:14 Gxctrl_2__mixin.v');
    return _v;
  }
  String get w {
    p('fixture.dart:1215:14 Gxctrl_2__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1222:8 CtxMixinSC.run');
    final c = 20;
    final u = ctxSrc;
    final a = "c10";
    final base = Gxctrl_2__mixin(a);
    final Gxctrl_2__mixin? o = c >= 0 && d() ? base : null;
    final r = o?.v;
    sinkString(r ?? "");
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1236:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_null_aware_field__call': flow_null_aware_field__call, 'flow_null_aware_field__generic': flow_null_aware_field__generic, 'flow_null_aware_field__file': flow_null_aware_field__file, 'flow_null_aware_field__pkg': flow_null_aware_field__pkg, 'flow_null_aware_field__closure': flow_null_aware_field__closure, 'flow_null_aware_field__iface': flow_null_aware_field__iface, 'flow_null_aware_field__field': flow_null_aware_field__field, 'flow_null_aware_field__elem': flow_null_aware_field__elem, 'flow_null_aware_cond__call': flow_null_aware_cond__call, 'flow_null_aware_cond__generic': flow_null_aware_cond__generic, 'flow_null_aware_cond__file': flow_null_aware_cond__file, 'flow_null_aware_cond__pkg': flow_null_aware_cond__pkg, 'flow_null_aware_cond__closure': flow_null_aware_cond__closure, 'flow_null_aware_cond__iface': flow_null_aware_cond__iface, 'flow_null_aware_cond__field': flow_null_aware_cond__field, 'flow_null_aware_cond__elem': flow_null_aware_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_null_aware_field_string__call': flow_null_aware_field_string__call, 'flow_null_aware_field_string__generic': flow_null_aware_field_string__generic, 'flow_null_aware_field_string__file': flow_null_aware_field_string__file, 'flow_null_aware_field_string__pkg': flow_null_aware_field_string__pkg, 'flow_null_aware_field_string__closure': flow_null_aware_field_string__closure, 'flow_null_aware_field_string__iface': flow_null_aware_field_string__iface, 'flow_null_aware_field_string__field': flow_null_aware_field_string__field, 'flow_null_aware_field_string__elem': flow_null_aware_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_null_aware_field__mixin': flow_null_aware_field__mixin, 'flow_null_aware_cond__mixin': flow_null_aware_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_null_aware_field_string__mixin': flow_null_aware_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
