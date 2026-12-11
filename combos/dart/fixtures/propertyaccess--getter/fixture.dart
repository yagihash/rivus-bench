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

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call(a).v;
  final y = Gxflow_getter_field__call(b).w;
  sink(x + y);
}

void flow_getter_field__call() {
  p('fixture.dart:36:6 flow_getter_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Gxflow_getter_field__generic {
  final int _v;
  Gxflow_getter_field__generic(this._v);
  int get v {
    p('fixture.dart:45:11 Gxflow_getter_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:49:11 Gxflow_getter_field__generic.w');
    return _v + _v;
  }
}

void flow_getter_field__generic() {
  p('fixture.dart:55:6 flow_getter_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic(a).v;
  final y = Gxflow_getter_field__generic(b).w;
  sink(x + y);
}

class Gxflow_getter_field__file {
  final int _v;
  Gxflow_getter_field__file(this._v);
  int get v {
    p('fixture.dart:75:11 Gxflow_getter_field__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:79:11 Gxflow_getter_field__file.w');
    return _v + _v;
  }
}

void flow_getter_field__file() {
  p('fixture.dart:85:6 flow_getter_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_getter_field__pkg() {
  p('fixture.dart:91:6 flow_getter_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Gxflow_getter_field__closure {
  final int _v;
  Gxflow_getter_field__closure(this._v);
  int get v {
    p('fixture.dart:100:11 Gxflow_getter_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:104:11 Gxflow_getter_field__closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure() {
  p('fixture.dart:110:6 flow_getter_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure(a).v;
    final y = Gxflow_getter_field__closure(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxflow_getter_field__iface {
  final int _v;
  Gxflow_getter_field__iface(this._v);
  int get v {
    p('fixture.dart:128:11 Gxflow_getter_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:132:11 Gxflow_getter_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:143:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface(a).v;
    final y = Gxflow_getter_field__iface(b).w;
    sink(x + y);
  }
}

void flow_getter_field__iface() {
  p('fixture.dart:154:6 flow_getter_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__field {
  final int _v;
  Gxflow_getter_field__field(this._v);
  int get v {
    p('fixture.dart:164:11 Gxflow_getter_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:168:11 Gxflow_getter_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_getter_field__field() {
  p('fixture.dart:178:6 flow_getter_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__field(a).v;
  final y = Gxflow_getter_field__field(b).w;
  sink(x + y);
}

class Gxflow_getter_field__elem {
  final int _v;
  Gxflow_getter_field__elem(this._v);
  int get v {
    p('fixture.dart:195:11 Gxflow_getter_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:199:11 Gxflow_getter_field__elem.w');
    return _v + _v;
  }
}

void flow_getter_field__elem() {
  p('fixture.dart:205:6 flow_getter_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__elem(a).v;
  final y = Gxflow_getter_field__elem(b).w;
  sink(x + y);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:221:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:225:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:231:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call(a).v;
  final y = Gxctrl_1__call(b).w;
  sink(x + y);
}

void ctrl_1__call() {
  p('fixture.dart:241:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:250:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:254:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:260:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:266:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic(a).v;
  final y = Gxctrl_1__generic(b).w;
  sink(x + y);
}

class Gxctrl_1__file {
  final int _v;
  Gxctrl_1__file(this._v);
  int get v {
    p('fixture.dart:280:11 Gxctrl_1__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:284:11 Gxctrl_1__file.w');
    return _v + _v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:290:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:296:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:305:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:309:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:315:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:318:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure(a).v;
    final y = Gxctrl_1__closure(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:333:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:337:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:348:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface(a).v;
    final y = Gxctrl_1__iface(b).w;
    sink(x + y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:359:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:369:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:373:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:383:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__field(a).v;
  final y = Gxctrl_1__field(b).w;
  sink(x + y);
}

class Gxctrl_1__elem {
  final int _v;
  Gxctrl_1__elem(this._v);
  int get v {
    p('fixture.dart:400:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:404:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:410:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__elem(a).v;
  final y = Gxctrl_1__elem(b).w;
  sink(x + y);
}

class Gxflow_getter_field_string__call {
  final String _v;
  Gxflow_getter_field_string__call(this._v);
  String get v {
    p('fixture.dart:426:14 Gxflow_getter_field_string__call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:430:14 Gxflow_getter_field_string__call.w');
    return _v + _v;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:436:6 ctxCallSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__call(a).v;
  final y = Gxflow_getter_field_string__call(b).w;
  sinkString(x + y);
}

void flow_getter_field_string__call() {
  p('fixture.dart:446:6 flow_getter_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Gxflow_getter_field_string__generic {
  final String _v;
  Gxflow_getter_field_string__generic(this._v);
  String get v {
    p('fixture.dart:455:14 Gxflow_getter_field_string__generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:459:14 Gxflow_getter_field_string__generic.w');
    return _v + _v;
  }
}

void flow_getter_field_string__generic() {
  p('fixture.dart:465:6 flow_getter_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:471:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__generic(a).v;
  final y = Gxflow_getter_field_string__generic(b).w;
  sinkString(x + y);
}

class Gxflow_getter_field_string__file {
  final String _v;
  Gxflow_getter_field_string__file(this._v);
  String get v {
    p('fixture.dart:485:14 Gxflow_getter_field_string__file.v');
    return _v;
  }
  String get w {
    p('fixture.dart:489:14 Gxflow_getter_field_string__file.w');
    return _v + _v;
  }
}

void flow_getter_field_string__file() {
  p('fixture.dart:495:6 flow_getter_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_getter_field_string__pkg() {
  p('fixture.dart:501:6 flow_getter_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Gxflow_getter_field_string__closure {
  final String _v;
  Gxflow_getter_field_string__closure(this._v);
  String get v {
    p('fixture.dart:510:14 Gxflow_getter_field_string__closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:514:14 Gxflow_getter_field_string__closure.w');
    return _v + _v;
  }
}

void flow_getter_field_string__closure() {
  p('fixture.dart:520:6 flow_getter_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:523:17 func-lit');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__closure(a).v;
    final y = Gxflow_getter_field_string__closure(b).w;
    sinkString(x + y);
  };
  ctxCl();
}

class Gxflow_getter_field_string__iface {
  final String _v;
  Gxflow_getter_field_string__iface(this._v);
  String get v {
    p('fixture.dart:538:14 Gxflow_getter_field_string__iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:542:14 Gxflow_getter_field_string__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:553:8 CtxImplSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__iface(a).v;
    final y = Gxflow_getter_field_string__iface(b).w;
    sinkString(x + y);
  }
}

void flow_getter_field_string__iface() {
  p('fixture.dart:564:6 flow_getter_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Gxflow_getter_field_string__field {
  final String _v;
  Gxflow_getter_field_string__field(this._v);
  String get v {
    p('fixture.dart:574:14 Gxflow_getter_field_string__field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:578:14 Gxflow_getter_field_string__field.w');
    return _v + _v;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_getter_field_string__field() {
  p('fixture.dart:588:6 flow_getter_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__field(a).v;
  final y = Gxflow_getter_field_string__field(b).w;
  sinkString(x + y);
}

class Gxflow_getter_field_string__elem {
  final String _v;
  Gxflow_getter_field_string__elem(this._v);
  String get v {
    p('fixture.dart:605:14 Gxflow_getter_field_string__elem.v');
    return _v;
  }
  String get w {
    p('fixture.dart:609:14 Gxflow_getter_field_string__elem.w');
    return _v + _v;
  }
}

void flow_getter_field_string__elem() {
  p('fixture.dart:615:6 flow_getter_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__elem(a).v;
  final y = Gxflow_getter_field_string__elem(b).w;
  sinkString(x + y);
}

class Gxctrl_2__call {
  final String _v;
  Gxctrl_2__call(this._v);
  String get v {
    p('fixture.dart:631:14 Gxctrl_2__call.v');
    return _v;
  }
  String get w {
    p('fixture.dart:635:14 Gxctrl_2__call.w');
    return _v + _v;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:641:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__call(a).v;
  final y = Gxctrl_2__call(b).w;
  sinkString(x + y);
}

void ctrl_2__call() {
  p('fixture.dart:651:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Gxctrl_2__generic {
  final String _v;
  Gxctrl_2__generic(this._v);
  String get v {
    p('fixture.dart:660:14 Gxctrl_2__generic.v');
    return _v;
  }
  String get w {
    p('fixture.dart:664:14 Gxctrl_2__generic.w');
    return _v + _v;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:670:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:676:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__generic(a).v;
  final y = Gxctrl_2__generic(b).w;
  sinkString(x + y);
}

class Gxctrl_2__file {
  final String _v;
  Gxctrl_2__file(this._v);
  String get v {
    p('fixture.dart:690:14 Gxctrl_2__file.v');
    return _v;
  }
  String get w {
    p('fixture.dart:694:14 Gxctrl_2__file.w');
    return _v + _v;
  }
}

void ctrl_2__file() {
  p('fixture.dart:700:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:706:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Gxctrl_2__closure {
  final String _v;
  Gxctrl_2__closure(this._v);
  String get v {
    p('fixture.dart:715:14 Gxctrl_2__closure.v');
    return _v;
  }
  String get w {
    p('fixture.dart:719:14 Gxctrl_2__closure.w');
    return _v + _v;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:725:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:728:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__closure(a).v;
    final y = Gxctrl_2__closure(b).w;
    sinkString(x + y);
  };
  ctxCl();
}

class Gxctrl_2__iface {
  final String _v;
  Gxctrl_2__iface(this._v);
  String get v {
    p('fixture.dart:743:14 Gxctrl_2__iface.v');
    return _v;
  }
  String get w {
    p('fixture.dart:747:14 Gxctrl_2__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:758:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__iface(a).v;
    final y = Gxctrl_2__iface(b).w;
    sinkString(x + y);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:769:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Gxctrl_2__field {
  final String _v;
  Gxctrl_2__field(this._v);
  String get v {
    p('fixture.dart:779:14 Gxctrl_2__field.v');
    return _v;
  }
  String get w {
    p('fixture.dart:783:14 Gxctrl_2__field.w');
    return _v + _v;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:793:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__field(a).v;
  final y = Gxctrl_2__field(b).w;
  sinkString(x + y);
}

class Gxctrl_2__elem {
  final String _v;
  Gxctrl_2__elem(this._v);
  String get v {
    p('fixture.dart:810:14 Gxctrl_2__elem.v');
    return _v;
  }
  String get w {
    p('fixture.dart:814:14 Gxctrl_2__elem.w');
    return _v + _v;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:820:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__elem(a).v;
  final y = Gxctrl_2__elem(b).w;
  sinkString(x + y);
}

class Gxflow_getter_field__mixin {
  final int _v;
  Gxflow_getter_field__mixin(this._v);
  int get v {
    p('fixture.dart:836:11 Gxflow_getter_field__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:840:11 Gxflow_getter_field__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:847:8 CtxMixinE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__mixin(a).v;
    final y = Gxflow_getter_field__mixin(b).w;
    sink(x + y);
  }
}

class CtxHostE with CtxMixinE {}

void flow_getter_field__mixin() {
  p('fixture.dart:860:6 flow_getter_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Gxctrl_1__mixin {
  final int _v;
  Gxctrl_1__mixin(this._v);
  int get v {
    p('fixture.dart:870:11 Gxctrl_1__mixin.v');
    return _v;
  }
  int get w {
    p('fixture.dart:874:11 Gxctrl_1__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:881:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__mixin(a).v;
    final y = Gxctrl_1__mixin(b).w;
    sink(x + y);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:894:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Gxflow_getter_field_string__mixin {
  final String _v;
  Gxflow_getter_field_string__mixin(this._v);
  String get v {
    p('fixture.dart:904:14 Gxflow_getter_field_string__mixin.v');
    return _v;
  }
  String get w {
    p('fixture.dart:908:14 Gxflow_getter_field_string__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:915:8 CtxMixinSE.run');
    final u = "c30";
    final a = ctxSrc;
    final b = "c20";
    final x = Gxflow_getter_field_string__mixin(a).v;
    final y = Gxflow_getter_field_string__mixin(b).w;
    sinkString(x + y);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_getter_field_string__mixin() {
  p('fixture.dart:928:6 flow_getter_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Gxctrl_2__mixin {
  final String _v;
  Gxctrl_2__mixin(this._v);
  String get v {
    p('fixture.dart:938:14 Gxctrl_2__mixin.v');
    return _v;
  }
  String get w {
    p('fixture.dart:942:14 Gxctrl_2__mixin.w');
    return _v + _v;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:949:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final x = Gxctrl_2__mixin(a).v;
    final y = Gxctrl_2__mixin(b).w;
    sinkString(x + y);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:962:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call': flow_getter_field__call, 'flow_getter_field__generic': flow_getter_field__generic, 'flow_getter_field__file': flow_getter_field__file, 'flow_getter_field__pkg': flow_getter_field__pkg, 'flow_getter_field__closure': flow_getter_field__closure, 'flow_getter_field__iface': flow_getter_field__iface, 'flow_getter_field__field': flow_getter_field__field, 'flow_getter_field__elem': flow_getter_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_getter_field_string__call': flow_getter_field_string__call, 'flow_getter_field_string__generic': flow_getter_field_string__generic, 'flow_getter_field_string__file': flow_getter_field_string__file, 'flow_getter_field_string__pkg': flow_getter_field_string__pkg, 'flow_getter_field_string__closure': flow_getter_field_string__closure, 'flow_getter_field_string__iface': flow_getter_field_string__iface, 'flow_getter_field_string__field': flow_getter_field_string__field, 'flow_getter_field_string__elem': flow_getter_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_getter_field__mixin': flow_getter_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_getter_field_string__mixin': flow_getter_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
