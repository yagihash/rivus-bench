import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ixflow_store_load__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:15:16 Ixflow_store_load__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:19:17 Ixflow_store_load__call.[]=');
    _v = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void flow_store_load__call() {
  p('fixture.dart:35:6 flow_store_load__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Ixflow_store_load__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:43:16 Ixflow_store_load__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:47:17 Ixflow_store_load__generic.[]=');
    _v = x;
  }
}

void flow_store_load__generic() {
  p('fixture.dart:53:6 flow_store_load__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:59:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:72:16 Ixflow_store_load__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:76:17 Ixflow_store_load__file.[]=');
    _v = x;
  }
}

void flow_store_load__file() {
  p('fixture.dart:82:6 flow_store_load__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_store_load__pkg() {
  p('fixture.dart:88:6 flow_store_load__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Ixflow_store_load__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:96:16 Ixflow_store_load__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:100:17 Ixflow_store_load__closure.[]=');
    _v = x;
  }
}

void flow_store_load__closure() {
  p('fixture.dart:106:6 flow_store_load__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:109:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixflow_store_load__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:123:16 Ixflow_store_load__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:127:17 Ixflow_store_load__iface.[]=');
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
    final b = Ixflow_store_load__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void flow_store_load__iface() {
  p('fixture.dart:149:6 flow_store_load__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Ixflow_store_load__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:158:16 Ixflow_store_load__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:162:17 Ixflow_store_load__field.[]=');
    _v = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_store_load__field() {
  p('fixture.dart:172:6 flow_store_load__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:188:16 Ixflow_store_load__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:192:17 Ixflow_store_load__elem.[]=');
    _v = x;
  }
}

void flow_store_load__elem() {
  p('fixture.dart:198:6 flow_store_load__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__call {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:213:16 Ixctrl_1__call.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:217:17 Ixctrl_1__call.[]=');
    _v = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:223:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__call();
  b[0] = a;
  final r = b[1];
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:233:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Ixctrl_1__generic {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:241:16 Ixctrl_1__generic.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:245:17 Ixctrl_1__generic.[]=');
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
  final b = Ixctrl_1__generic();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__file {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:270:16 Ixctrl_1__file.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:274:17 Ixctrl_1__file.[]=');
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

class Ixctrl_1__closure {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:294:16 Ixctrl_1__closure.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:298:17 Ixctrl_1__closure.[]=');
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
    final b = Ixctrl_1__closure();
    b[0] = a;
    final r = b[1];
    sink(r);
  };
  ctxCl();
}

class Ixctrl_1__iface {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:321:16 Ixctrl_1__iface.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:325:17 Ixctrl_1__iface.[]=');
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
    final b = Ixctrl_1__iface();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:347:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Ixctrl_1__field {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:356:16 Ixctrl_1__field.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:360:17 Ixctrl_1__field.[]=');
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
  final b = Ixctrl_1__field();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__elem {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:386:16 Ixctrl_1__elem.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:390:17 Ixctrl_1__elem.[]=');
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
  final b = Ixctrl_1__elem();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load_string__call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:411:19 Ixflow_store_load_string__call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:415:17 Ixflow_store_load_string__call.[]=');
    _v = x;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:421:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void flow_store_load_string__call() {
  p('fixture.dart:431:6 flow_store_load_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Ixflow_store_load_string__generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:439:19 Ixflow_store_load_string__generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:443:17 Ixflow_store_load_string__generic.[]=');
    _v = x;
  }
}

void flow_store_load_string__generic() {
  p('fixture.dart:449:6 flow_store_load_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:455:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixflow_store_load_string__file {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:468:19 Ixflow_store_load_string__file.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:472:17 Ixflow_store_load_string__file.[]=');
    _v = x;
  }
}

void flow_store_load_string__file() {
  p('fixture.dart:478:6 flow_store_load_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_store_load_string__pkg() {
  p('fixture.dart:484:6 flow_store_load_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Ixflow_store_load_string__closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:492:19 Ixflow_store_load_string__closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:496:17 Ixflow_store_load_string__closure.[]=');
    _v = x;
  }
}

void flow_store_load_string__closure() {
  p('fixture.dart:502:6 flow_store_load_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:505:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxCl();
}

class Ixflow_store_load_string__iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:519:19 Ixflow_store_load_string__iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:523:17 Ixflow_store_load_string__iface.[]=');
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
    final b = Ixflow_store_load_string__iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void flow_store_load_string__iface() {
  p('fixture.dart:545:6 flow_store_load_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Ixflow_store_load_string__field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:554:19 Ixflow_store_load_string__field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:558:17 Ixflow_store_load_string__field.[]=');
    _v = x;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_store_load_string__field() {
  p('fixture.dart:568:6 flow_store_load_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__field();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixflow_store_load_string__elem {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:584:19 Ixflow_store_load_string__elem.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:588:17 Ixflow_store_load_string__elem.[]=');
    _v = x;
  }
}

void flow_store_load_string__elem() {
  p('fixture.dart:594:6 flow_store_load_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__elem();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_2__call {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:609:19 Ixctrl_2__call.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:613:17 Ixctrl_2__call.[]=');
    _v = x;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:619:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__call();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:629:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Ixctrl_2__generic {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:637:19 Ixctrl_2__generic.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:641:17 Ixctrl_2__generic.[]=');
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
  final b = Ixctrl_2__generic();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_2__file {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:666:19 Ixctrl_2__file.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:670:17 Ixctrl_2__file.[]=');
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

class Ixctrl_2__closure {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:690:19 Ixctrl_2__closure.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:694:17 Ixctrl_2__closure.[]=');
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
    final b = Ixctrl_2__closure();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  };
  ctxCl();
}

class Ixctrl_2__iface {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:717:19 Ixctrl_2__iface.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:721:17 Ixctrl_2__iface.[]=');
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
    final b = Ixctrl_2__iface();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:743:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Ixctrl_2__field {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:752:19 Ixctrl_2__field.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:756:17 Ixctrl_2__field.[]=');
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
  final b = Ixctrl_2__field();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_2__elem {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:782:19 Ixctrl_2__elem.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:786:17 Ixctrl_2__elem.[]=');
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
  final b = Ixctrl_2__elem();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixflow_store_load__mixin {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:807:16 Ixflow_store_load__mixin.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:811:17 Ixflow_store_load__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:818:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Ixflow_store_load__mixin();
    b[0] = a;
    final r = b[1];
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_store_load__mixin() {
  p('fixture.dart:831:6 flow_store_load__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Ixctrl_1__mixin {
  int _v = 0;
  int operator [](int i) {
    p('fixture.dart:840:16 Ixctrl_1__mixin.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('fixture.dart:844:17 Ixctrl_1__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:851:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Ixctrl_1__mixin();
    b[0] = a;
    final r = b[1];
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

class Ixflow_store_load_string__mixin {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:873:19 Ixflow_store_load_string__mixin.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:877:17 Ixflow_store_load_string__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:884:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Ixflow_store_load_string__mixin();
    b[0] = a;
    final r = b[1];
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_store_load_string__mixin() {
  p('fixture.dart:897:6 flow_store_load_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Ixctrl_2__mixin {
  String _v = "";
  String operator [](int i) {
    p('fixture.dart:906:19 Ixctrl_2__mixin.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('fixture.dart:910:17 Ixctrl_2__mixin.[]=');
    _v = x;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:917:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Ixctrl_2__mixin();
    b[0] = a;
    final r = b[1];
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

final Map<String, dynamic Function()> flowVariants = {'flow_store_load__call': flow_store_load__call, 'flow_store_load__generic': flow_store_load__generic, 'flow_store_load__file': flow_store_load__file, 'flow_store_load__pkg': flow_store_load__pkg, 'flow_store_load__closure': flow_store_load__closure, 'flow_store_load__iface': flow_store_load__iface, 'flow_store_load__field': flow_store_load__field, 'flow_store_load__elem': flow_store_load__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_store_load_string__call': flow_store_load_string__call, 'flow_store_load_string__generic': flow_store_load_string__generic, 'flow_store_load_string__file': flow_store_load_string__file, 'flow_store_load_string__pkg': flow_store_load_string__pkg, 'flow_store_load_string__closure': flow_store_load_string__closure, 'flow_store_load_string__iface': flow_store_load_string__iface, 'flow_store_load_string__field': flow_store_load_string__field, 'flow_store_load_string__elem': flow_store_load_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_store_load__mixin': flow_store_load__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_store_load_string__mixin': flow_store_load_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
