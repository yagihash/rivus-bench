import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_set_get__call {
  int _v = 0;
  int get v {
    p('fixture.dart:15:11 Bxflow_set_get__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:19:7 Bxflow_set_get__call.v');
    _v = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__call();
  b.v = a;
  final r = b.v;
  sink(r);
}

void flow_set_get__call() {
  p('fixture.dart:35:6 flow_set_get__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_set_get__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:43:11 Bxflow_set_get__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:47:7 Bxflow_set_get__generic.v');
    _v = x;
  }
}

void flow_set_get__generic() {
  p('fixture.dart:53:6 flow_set_get__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__generic();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get__file {
  int _v = 0;
  int get v {
    p('fixture.dart:72:11 Bxflow_set_get__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:76:7 Bxflow_set_get__file.v');
    _v = x;
  }
}

void flow_set_get__file() {
  p('fixture.dart:82:6 flow_set_get__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_set_get__pkg() {
  p('fixture.dart:88:6 flow_set_get__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_set_get__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:96:11 Bxflow_set_get__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:100:7 Bxflow_set_get__closure.v');
    _v = x;
  }
}

void flow_set_get__closure() {
  p('fixture.dart:106:6 flow_set_get__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__closure();
    b.v = a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Bxflow_set_get__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:123:11 Bxflow_set_get__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:127:7 Bxflow_set_get__iface.v');
    _v = x;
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
    final b = Bxflow_set_get__iface();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

void flow_set_get__iface() {
  p('fixture.dart:149:6 flow_set_get__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_set_get__field {
  int _v = 0;
  int get v {
    p('fixture.dart:158:11 Bxflow_set_get__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:162:7 Bxflow_set_get__field.v');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_set_get__field() {
  p('fixture.dart:172:6 flow_set_get__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__field();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:188:11 Bxflow_set_get__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:192:7 Bxflow_set_get__elem.v');
    _v = x;
  }
}

void flow_set_get__elem() {
  p('fixture.dart:198:6 flow_set_get__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__elem();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__call {
  int _v = 0;
  int get v {
    p('fixture.dart:213:11 Bxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:217:7 Bxctrl_1__call.v');
    _v = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  b.v = a;
  final r = b.v;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:233:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  int _v = 0;
  int get v {
    p('fixture.dart:241:11 Bxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:245:7 Bxctrl_1__generic.v');
    _v = x;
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
  final b = Bxctrl_1__generic();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__file {
  int _v = 0;
  int get v {
    p('fixture.dart:270:11 Bxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:274:7 Bxctrl_1__file.v');
    _v = x;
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

class Bxctrl_1__closure {
  int _v = 0;
  int get v {
    p('fixture.dart:294:11 Bxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:298:7 Bxctrl_1__closure.v');
    _v = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:304:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:307:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    b.v = a;
    final r = b.v;
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  int _v = 0;
  int get v {
    p('fixture.dart:321:11 Bxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Bxctrl_1__iface.v');
    _v = x;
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
    final b = Bxctrl_1__iface();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:347:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  int _v = 0;
  int get v {
    p('fixture.dart:356:11 Bxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:360:7 Bxctrl_1__field.v');
    _v = x;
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
  final b = Bxctrl_1__field();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__elem {
  int _v = 0;
  int get v {
    p('fixture.dart:386:11 Bxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:390:7 Bxctrl_1__elem.v');
    _v = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:396:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get_string__call {
  String _v = "";
  String get v {
    p('fixture.dart:411:14 Bxflow_set_get_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:415:7 Bxflow_set_get_string__call.v');
    _v = x;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:421:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__call();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

void flow_set_get_string__call() {
  p('fixture.dart:431:6 flow_set_get_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Bxflow_set_get_string__generic {
  String _v = "";
  String get v {
    p('fixture.dart:439:14 Bxflow_set_get_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:443:7 Bxflow_set_get_string__generic.v');
    _v = x;
  }
}

void flow_set_get_string__generic() {
  p('fixture.dart:449:6 flow_set_get_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:455:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__generic();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxflow_set_get_string__file {
  String _v = "";
  String get v {
    p('fixture.dart:468:14 Bxflow_set_get_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:472:7 Bxflow_set_get_string__file.v');
    _v = x;
  }
}

void flow_set_get_string__file() {
  p('fixture.dart:478:6 flow_set_get_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_set_get_string__pkg() {
  p('fixture.dart:484:6 flow_set_get_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Bxflow_set_get_string__closure {
  String _v = "";
  String get v {
    p('fixture.dart:492:14 Bxflow_set_get_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:496:7 Bxflow_set_get_string__closure.v');
    _v = x;
  }
}

void flow_set_get_string__closure() {
  p('fixture.dart:502:6 flow_set_get_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:505:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_set_get_string__closure();
    b.v = a;
    final r = b.v;
    sinkString(r);
  };
  ctxCl();
}

class Bxflow_set_get_string__iface {
  String _v = "";
  String get v {
    p('fixture.dart:519:14 Bxflow_set_get_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:523:7 Bxflow_set_get_string__iface.v');
    _v = x;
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
    final b = Bxflow_set_get_string__iface();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

void flow_set_get_string__iface() {
  p('fixture.dart:545:6 flow_set_get_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Bxflow_set_get_string__field {
  String _v = "";
  String get v {
    p('fixture.dart:554:14 Bxflow_set_get_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:558:7 Bxflow_set_get_string__field.v');
    _v = x;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_set_get_string__field() {
  p('fixture.dart:568:6 flow_set_get_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__field();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxflow_set_get_string__elem {
  String _v = "";
  String get v {
    p('fixture.dart:584:14 Bxflow_set_get_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:588:7 Bxflow_set_get_string__elem.v');
    _v = x;
  }
}

void flow_set_get_string__elem() {
  p('fixture.dart:594:6 flow_set_get_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__elem();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_2__call {
  String _v = "";
  String get v {
    p('fixture.dart:609:14 Bxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:613:7 Bxctrl_2__call.v');
    _v = x;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:619:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__call();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:629:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Bxctrl_2__generic {
  String _v = "";
  String get v {
    p('fixture.dart:637:14 Bxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:641:7 Bxctrl_2__generic.v');
    _v = x;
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
  final b = Bxctrl_2__generic();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_2__file {
  String _v = "";
  String get v {
    p('fixture.dart:666:14 Bxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:670:7 Bxctrl_2__file.v');
    _v = x;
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

class Bxctrl_2__closure {
  String _v = "";
  String get v {
    p('fixture.dart:690:14 Bxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:694:7 Bxctrl_2__closure.v');
    _v = x;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:700:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:703:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__closure();
    b.v = a;
    final r = b.v;
    sinkString(r);
  };
  ctxCl();
}

class Bxctrl_2__iface {
  String _v = "";
  String get v {
    p('fixture.dart:717:14 Bxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:721:7 Bxctrl_2__iface.v');
    _v = x;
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
    final b = Bxctrl_2__iface();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:743:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Bxctrl_2__field {
  String _v = "";
  String get v {
    p('fixture.dart:752:14 Bxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:756:7 Bxctrl_2__field.v');
    _v = x;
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
  final b = Bxctrl_2__field();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_2__elem {
  String _v = "";
  String get v {
    p('fixture.dart:782:14 Bxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:786:7 Bxctrl_2__elem.v');
    _v = x;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:792:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__elem();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxflow_set_get__mixin {
  int _v = 0;
  int get v {
    p('fixture.dart:807:11 Bxflow_set_get__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:811:7 Bxflow_set_get__mixin.v');
    _v = x;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:818:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_set_get__mixin();
    b.v = a;
    final r = b.v;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_set_get__mixin() {
  p('fixture.dart:831:6 flow_set_get__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Bxctrl_1__mixin {
  int _v = 0;
  int get v {
    p('fixture.dart:840:11 Bxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:844:7 Bxctrl_1__mixin.v');
    _v = x;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:851:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__mixin();
    b.v = a;
    final r = b.v;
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

class Bxflow_set_get_string__mixin {
  String _v = "";
  String get v {
    p('fixture.dart:873:14 Bxflow_set_get_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:877:7 Bxflow_set_get_string__mixin.v');
    _v = x;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:884:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_set_get_string__mixin();
    b.v = a;
    final r = b.v;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_set_get_string__mixin() {
  p('fixture.dart:897:6 flow_set_get_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Bxctrl_2__mixin {
  String _v = "";
  String get v {
    p('fixture.dart:906:14 Bxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:910:7 Bxctrl_2__mixin.v');
    _v = x;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:917:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__mixin();
    b.v = a;
    final r = b.v;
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

final Map<String, dynamic Function()> flowVariants = {'flow_set_get__call': flow_set_get__call, 'flow_set_get__generic': flow_set_get__generic, 'flow_set_get__file': flow_set_get__file, 'flow_set_get__pkg': flow_set_get__pkg, 'flow_set_get__closure': flow_set_get__closure, 'flow_set_get__iface': flow_set_get__iface, 'flow_set_get__field': flow_set_get__field, 'flow_set_get__elem': flow_set_get__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_set_get_string__call': flow_set_get_string__call, 'flow_set_get_string__generic': flow_set_get_string__generic, 'flow_set_get_string__file': flow_set_get_string__file, 'flow_set_get_string__pkg': flow_set_get_string__pkg, 'flow_set_get_string__closure': flow_set_get_string__closure, 'flow_set_get_string__iface': flow_set_get_string__iface, 'flow_set_get_string__field': flow_set_get_string__field, 'flow_set_get_string__elem': flow_set_get_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_set_get__mixin': flow_set_get__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_set_get_string__mixin': flow_set_get_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
