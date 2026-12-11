import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:15:7 Stflow_setter_arg_field__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:19:11 Stflow_setter_arg_field__call.s');
    return _s;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__call();
  o.s = a;
  final r = o.s;
  sink(r);
}

void flow_setter_arg_field__call() {
  p('fixture.dart:35:6 flow_setter_arg_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Stflow_setter_arg_field__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:43:7 Stflow_setter_arg_field__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:47:11 Stflow_setter_arg_field__generic.s');
    return _s;
  }
}

void flow_setter_arg_field__generic() {
  p('fixture.dart:53:6 flow_setter_arg_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__generic();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stflow_setter_arg_field__file {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:72:7 Stflow_setter_arg_field__file.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:76:11 Stflow_setter_arg_field__file.s');
    return _s;
  }
}

void flow_setter_arg_field__file() {
  p('fixture.dart:82:6 flow_setter_arg_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_setter_arg_field__pkg() {
  p('fixture.dart:88:6 flow_setter_arg_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Stflow_setter_arg_field__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:96:7 Stflow_setter_arg_field__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:100:11 Stflow_setter_arg_field__closure.s');
    return _s;
  }
}

void flow_setter_arg_field__closure() {
  p('fixture.dart:106:6 flow_setter_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__closure();
    o.s = a;
    final r = o.s;
    sink(r);
  };
  ctxCl();
}

class Stflow_setter_arg_field__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:123:7 Stflow_setter_arg_field__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:127:11 Stflow_setter_arg_field__iface.s');
    return _s;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:138:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__iface();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

void flow_setter_arg_field__iface() {
  p('fixture.dart:149:6 flow_setter_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Stflow_setter_arg_field__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:158:7 Stflow_setter_arg_field__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:162:11 Stflow_setter_arg_field__field.s');
    return _s;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_setter_arg_field__field() {
  p('fixture.dart:172:6 flow_setter_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__field();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stflow_setter_arg_field__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:188:7 Stflow_setter_arg_field__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:192:11 Stflow_setter_arg_field__elem.s');
    return _s;
  }
}

void flow_setter_arg_field__elem() {
  p('fixture.dart:198:6 flow_setter_arg_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__elem();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:213:7 Stctrl_1__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:217:11 Stctrl_1__call.s');
    return _s;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__call();
  o.s = a;
  final r = o.s;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:233:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Stctrl_1__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:241:7 Stctrl_1__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:245:11 Stctrl_1__generic.s');
    return _s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:251:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:257:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__generic();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1__file {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:270:7 Stctrl_1__file.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:274:11 Stctrl_1__file.s');
    return _s;
  }
}

void ctrl_1__file() {
  p('fixture.dart:280:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:286:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Stctrl_1__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:294:7 Stctrl_1__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:298:11 Stctrl_1__closure.s');
    return _s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:304:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:307:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__closure();
    o.s = a;
    final r = o.s;
    sink(r);
  };
  ctxCl();
}

class Stctrl_1__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:321:7 Stctrl_1__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:325:11 Stctrl_1__iface.s');
    return _s;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__iface();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:347:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Stctrl_1__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:356:7 Stctrl_1__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:360:11 Stctrl_1__field.s');
    return _s;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:370:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__field();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:386:7 Stctrl_1__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:390:11 Stctrl_1__elem.s');
    return _s;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:396:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__elem();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stflow_setter_arg_field_string__call {
  String _s = "";
  set s(String v) {
    p('fixture.dart:411:7 Stflow_setter_arg_field_string__call.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:415:14 Stflow_setter_arg_field_string__call.s');
    return _s;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:421:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__call();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

void flow_setter_arg_field_string__call() {
  p('fixture.dart:431:6 flow_setter_arg_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Stflow_setter_arg_field_string__generic {
  String _s = "";
  set s(String v) {
    p('fixture.dart:439:7 Stflow_setter_arg_field_string__generic.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:443:14 Stflow_setter_arg_field_string__generic.s');
    return _s;
  }
}

void flow_setter_arg_field_string__generic() {
  p('fixture.dart:449:6 flow_setter_arg_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:455:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__generic();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stflow_setter_arg_field_string__file {
  String _s = "";
  set s(String v) {
    p('fixture.dart:468:7 Stflow_setter_arg_field_string__file.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:472:14 Stflow_setter_arg_field_string__file.s');
    return _s;
  }
}

void flow_setter_arg_field_string__file() {
  p('fixture.dart:478:6 flow_setter_arg_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_setter_arg_field_string__pkg() {
  p('fixture.dart:484:6 flow_setter_arg_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Stflow_setter_arg_field_string__closure {
  String _s = "";
  set s(String v) {
    p('fixture.dart:492:7 Stflow_setter_arg_field_string__closure.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:496:14 Stflow_setter_arg_field_string__closure.s');
    return _s;
  }
}

void flow_setter_arg_field_string__closure() {
  p('fixture.dart:502:6 flow_setter_arg_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:505:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final o = Stflow_setter_arg_field_string__closure();
    o.s = a;
    final r = o.s;
    sinkString(r);
  };
  ctxCl();
}

class Stflow_setter_arg_field_string__iface {
  String _s = "";
  set s(String v) {
    p('fixture.dart:519:7 Stflow_setter_arg_field_string__iface.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:523:14 Stflow_setter_arg_field_string__iface.s');
    return _s;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:534:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Stflow_setter_arg_field_string__iface();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

void flow_setter_arg_field_string__iface() {
  p('fixture.dart:545:6 flow_setter_arg_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Stflow_setter_arg_field_string__field {
  String _s = "";
  set s(String v) {
    p('fixture.dart:554:7 Stflow_setter_arg_field_string__field.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:558:14 Stflow_setter_arg_field_string__field.s');
    return _s;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_setter_arg_field_string__field() {
  p('fixture.dart:568:6 flow_setter_arg_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__field();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stflow_setter_arg_field_string__elem {
  String _s = "";
  set s(String v) {
    p('fixture.dart:584:7 Stflow_setter_arg_field_string__elem.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:588:14 Stflow_setter_arg_field_string__elem.s');
    return _s;
  }
}

void flow_setter_arg_field_string__elem() {
  p('fixture.dart:594:6 flow_setter_arg_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__elem();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stctrl_2__call {
  String _s = "";
  set s(String v) {
    p('fixture.dart:609:7 Stctrl_2__call.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:613:14 Stctrl_2__call.s');
    return _s;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:619:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__call();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:629:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Stctrl_2__generic {
  String _s = "";
  set s(String v) {
    p('fixture.dart:637:7 Stctrl_2__generic.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:641:14 Stctrl_2__generic.s');
    return _s;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:647:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:653:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__generic();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stctrl_2__file {
  String _s = "";
  set s(String v) {
    p('fixture.dart:666:7 Stctrl_2__file.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:670:14 Stctrl_2__file.s');
    return _s;
  }
}

void ctrl_2__file() {
  p('fixture.dart:676:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:682:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Stctrl_2__closure {
  String _s = "";
  set s(String v) {
    p('fixture.dart:690:7 Stctrl_2__closure.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:694:14 Stctrl_2__closure.s');
    return _s;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:700:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:703:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final o = Stctrl_2__closure();
    o.s = a;
    final r = o.s;
    sinkString(r);
  };
  ctxCl();
}

class Stctrl_2__iface {
  String _s = "";
  set s(String v) {
    p('fixture.dart:717:7 Stctrl_2__iface.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:721:14 Stctrl_2__iface.s');
    return _s;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:732:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Stctrl_2__iface();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:743:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Stctrl_2__field {
  String _s = "";
  set s(String v) {
    p('fixture.dart:752:7 Stctrl_2__field.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:756:14 Stctrl_2__field.s');
    return _s;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:766:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__field();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stctrl_2__elem {
  String _s = "";
  set s(String v) {
    p('fixture.dart:782:7 Stctrl_2__elem.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:786:14 Stctrl_2__elem.s');
    return _s;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:792:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__elem();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stflow_setter_arg_field__mixin {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:807:7 Stflow_setter_arg_field__mixin.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:811:11 Stflow_setter_arg_field__mixin.s');
    return _s;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:818:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__mixin();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_setter_arg_field__mixin() {
  p('fixture.dart:831:6 flow_setter_arg_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Stctrl_1__mixin {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:840:7 Stctrl_1__mixin.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:844:11 Stctrl_1__mixin.s');
    return _s;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:851:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__mixin();
    o.s = a;
    final r = o.s;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:864:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Stflow_setter_arg_field_string__mixin {
  String _s = "";
  set s(String v) {
    p('fixture.dart:873:7 Stflow_setter_arg_field_string__mixin.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:877:14 Stflow_setter_arg_field_string__mixin.s');
    return _s;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:884:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final o = Stflow_setter_arg_field_string__mixin();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_setter_arg_field_string__mixin() {
  p('fixture.dart:897:6 flow_setter_arg_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Stctrl_2__mixin {
  String _s = "";
  set s(String v) {
    p('fixture.dart:906:7 Stctrl_2__mixin.s=');
    _s = v;
  }
  String get s {
    p('fixture.dart:910:14 Stctrl_2__mixin.s');
    return _s;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:917:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final o = Stctrl_2__mixin();
    o.s = a;
    final r = o.s;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:930:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__call': flow_setter_arg_field__call, 'flow_setter_arg_field__generic': flow_setter_arg_field__generic, 'flow_setter_arg_field__file': flow_setter_arg_field__file, 'flow_setter_arg_field__pkg': flow_setter_arg_field__pkg, 'flow_setter_arg_field__closure': flow_setter_arg_field__closure, 'flow_setter_arg_field__iface': flow_setter_arg_field__iface, 'flow_setter_arg_field__field': flow_setter_arg_field__field, 'flow_setter_arg_field__elem': flow_setter_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_setter_arg_field_string__call': flow_setter_arg_field_string__call, 'flow_setter_arg_field_string__generic': flow_setter_arg_field_string__generic, 'flow_setter_arg_field_string__file': flow_setter_arg_field_string__file, 'flow_setter_arg_field_string__pkg': flow_setter_arg_field_string__pkg, 'flow_setter_arg_field_string__closure': flow_setter_arg_field_string__closure, 'flow_setter_arg_field_string__iface': flow_setter_arg_field_string__iface, 'flow_setter_arg_field_string__field': flow_setter_arg_field_string__field, 'flow_setter_arg_field_string__elem': flow_setter_arg_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_setter_arg_field__mixin': flow_setter_arg_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_setter_arg_field_string__mixin': flow_setter_arg_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
