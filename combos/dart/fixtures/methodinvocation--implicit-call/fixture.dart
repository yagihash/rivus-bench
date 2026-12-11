import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_implicit_call_arg_result__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_implicit_call_arg_result__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_implicit_call_arg_result__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_implicit_call_arg_result__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_implicit_call_arg_result__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_implicit_call_arg_result__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_implicit_call_arg_result__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__call();
  final r = o(a);
  sink(r);
}

void flow_implicit_call_arg_result__call() {
  p('fixture.dart:53:6 flow_implicit_call_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_implicit_call_arg_result__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__generic? next;
  int get v {
    p('fixture.dart:64:11 Fxflow_implicit_call_arg_result__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:68:7 Fxflow_implicit_call_arg_result__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:72:8 Fxflow_implicit_call_arg_result__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:76:7 Fxflow_implicit_call_arg_result__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:80:7 Fxflow_implicit_call_arg_result__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:84:7 Fxflow_implicit_call_arg_result__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result__generic() {
  p('fixture.dart:90:6 flow_implicit_call_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:96:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__generic();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__file? next;
  int get v {
    p('fixture.dart:111:11 Fxflow_implicit_call_arg_result__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:115:7 Fxflow_implicit_call_arg_result__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:119:8 Fxflow_implicit_call_arg_result__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:123:7 Fxflow_implicit_call_arg_result__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:127:7 Fxflow_implicit_call_arg_result__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:131:7 Fxflow_implicit_call_arg_result__file.call');
    return a;
  }
}

void flow_implicit_call_arg_result__file() {
  p('fixture.dart:137:6 flow_implicit_call_arg_result__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_implicit_call_arg_result__pkg() {
  p('fixture.dart:143:6 flow_implicit_call_arg_result__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_implicit_call_arg_result__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__closure? next;
  int get v {
    p('fixture.dart:154:11 Fxflow_implicit_call_arg_result__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:158:7 Fxflow_implicit_call_arg_result__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:162:8 Fxflow_implicit_call_arg_result__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:166:7 Fxflow_implicit_call_arg_result__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:170:7 Fxflow_implicit_call_arg_result__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:174:7 Fxflow_implicit_call_arg_result__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result__closure() {
  p('fixture.dart:180:6 flow_implicit_call_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:183:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__closure();
    final r = o(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_implicit_call_arg_result__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__iface? next;
  int get v {
    p('fixture.dart:199:11 Fxflow_implicit_call_arg_result__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:203:7 Fxflow_implicit_call_arg_result__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:207:8 Fxflow_implicit_call_arg_result__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:211:7 Fxflow_implicit_call_arg_result__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:215:7 Fxflow_implicit_call_arg_result__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:219:7 Fxflow_implicit_call_arg_result__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:230:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__iface();
    final r = o(a);
    sink(r);
  }
}

void flow_implicit_call_arg_result__iface() {
  p('fixture.dart:240:6 flow_implicit_call_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_implicit_call_arg_result__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__field? next;
  int get v {
    p('fixture.dart:252:11 Fxflow_implicit_call_arg_result__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:256:7 Fxflow_implicit_call_arg_result__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:260:8 Fxflow_implicit_call_arg_result__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:264:7 Fxflow_implicit_call_arg_result__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:268:7 Fxflow_implicit_call_arg_result__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:272:7 Fxflow_implicit_call_arg_result__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_implicit_call_arg_result__field() {
  p('fixture.dart:282:6 flow_implicit_call_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__field();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__elem? next;
  int get v {
    p('fixture.dart:300:11 Fxflow_implicit_call_arg_result__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:304:7 Fxflow_implicit_call_arg_result__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:308:8 Fxflow_implicit_call_arg_result__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:312:7 Fxflow_implicit_call_arg_result__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:316:7 Fxflow_implicit_call_arg_result__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:320:7 Fxflow_implicit_call_arg_result__elem.call');
    return a;
  }
}

void flow_implicit_call_arg_result__elem() {
  p('fixture.dart:326:6 flow_implicit_call_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result__elem();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:343:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:347:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:351:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:355:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:359:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:363:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:369:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final r = o(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:378:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:389:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:393:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:397:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:401:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:405:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:409:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:415:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:421:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:436:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:440:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:444:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:448:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:452:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:456:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:462:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:468:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:479:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:483:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:487:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:491:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:495:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:499:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:505:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:508:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final r = o(a);
    sink(r);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__iface? next;
  int get v {
    p('fixture.dart:524:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:528:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:532:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:536:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:540:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:544:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:555:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final r = o(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:565:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__field? next;
  int get v {
    p('fixture.dart:577:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:581:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:585:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:589:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:593:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:597:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:607:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  final r = o(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:625:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:629:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:633:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:637:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:641:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:645:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:651:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final r = o(a);
  sink(r);
}

class Fxflow_implicit_call_arg_result_string__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__call? next;
  String get v {
    p('fixture.dart:668:14 Fxflow_implicit_call_arg_result_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:672:7 Fxflow_implicit_call_arg_result_string__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:676:8 Fxflow_implicit_call_arg_result_string__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:680:10 Fxflow_implicit_call_arg_result_string__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:684:10 Fxflow_implicit_call_arg_result_string__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:688:10 Fxflow_implicit_call_arg_result_string__call.call');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:694:6 ctxCallSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__call();
  final r = o(a);
  sinkString(r);
}

void flow_implicit_call_arg_result_string__call() {
  p('fixture.dart:703:6 flow_implicit_call_arg_result_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_implicit_call_arg_result_string__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__generic? next;
  String get v {
    p('fixture.dart:714:14 Fxflow_implicit_call_arg_result_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:718:7 Fxflow_implicit_call_arg_result_string__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:722:8 Fxflow_implicit_call_arg_result_string__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:726:10 Fxflow_implicit_call_arg_result_string__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:730:10 Fxflow_implicit_call_arg_result_string__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:734:10 Fxflow_implicit_call_arg_result_string__generic.call');
    return a;
  }
}

void flow_implicit_call_arg_result_string__generic() {
  p('fixture.dart:740:6 flow_implicit_call_arg_result_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:746:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__generic();
  final r = o(a);
  sinkString(r);
}

class Fxflow_implicit_call_arg_result_string__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__file? next;
  String get v {
    p('fixture.dart:761:14 Fxflow_implicit_call_arg_result_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:765:7 Fxflow_implicit_call_arg_result_string__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:769:8 Fxflow_implicit_call_arg_result_string__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:773:10 Fxflow_implicit_call_arg_result_string__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:777:10 Fxflow_implicit_call_arg_result_string__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:781:10 Fxflow_implicit_call_arg_result_string__file.call');
    return a;
  }
}

void flow_implicit_call_arg_result_string__file() {
  p('fixture.dart:787:6 flow_implicit_call_arg_result_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_implicit_call_arg_result_string__pkg() {
  p('fixture.dart:793:6 flow_implicit_call_arg_result_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_implicit_call_arg_result_string__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__closure? next;
  String get v {
    p('fixture.dart:804:14 Fxflow_implicit_call_arg_result_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:808:7 Fxflow_implicit_call_arg_result_string__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:812:8 Fxflow_implicit_call_arg_result_string__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:816:10 Fxflow_implicit_call_arg_result_string__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:820:10 Fxflow_implicit_call_arg_result_string__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:824:10 Fxflow_implicit_call_arg_result_string__closure.call');
    return a;
  }
}

void flow_implicit_call_arg_result_string__closure() {
  p('fixture.dart:830:6 flow_implicit_call_arg_result_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:833:17 func-lit');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result_string__closure();
    final r = o(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_implicit_call_arg_result_string__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__iface? next;
  String get v {
    p('fixture.dart:849:14 Fxflow_implicit_call_arg_result_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:853:7 Fxflow_implicit_call_arg_result_string__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:857:8 Fxflow_implicit_call_arg_result_string__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:861:10 Fxflow_implicit_call_arg_result_string__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:865:10 Fxflow_implicit_call_arg_result_string__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:869:10 Fxflow_implicit_call_arg_result_string__iface.call');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:880:8 CtxImplSE.run');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result_string__iface();
    final r = o(a);
    sinkString(r);
  }
}

void flow_implicit_call_arg_result_string__iface() {
  p('fixture.dart:890:6 flow_implicit_call_arg_result_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_implicit_call_arg_result_string__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__field? next;
  String get v {
    p('fixture.dart:902:14 Fxflow_implicit_call_arg_result_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:906:7 Fxflow_implicit_call_arg_result_string__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:910:8 Fxflow_implicit_call_arg_result_string__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:914:10 Fxflow_implicit_call_arg_result_string__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:918:10 Fxflow_implicit_call_arg_result_string__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:922:10 Fxflow_implicit_call_arg_result_string__field.call');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_implicit_call_arg_result_string__field() {
  p('fixture.dart:932:6 flow_implicit_call_arg_result_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__field();
  final r = o(a);
  sinkString(r);
}

class Fxflow_implicit_call_arg_result_string__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__elem? next;
  String get v {
    p('fixture.dart:950:14 Fxflow_implicit_call_arg_result_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:954:7 Fxflow_implicit_call_arg_result_string__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:958:8 Fxflow_implicit_call_arg_result_string__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:962:10 Fxflow_implicit_call_arg_result_string__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:966:10 Fxflow_implicit_call_arg_result_string__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:970:10 Fxflow_implicit_call_arg_result_string__elem.call');
    return a;
  }
}

void flow_implicit_call_arg_result_string__elem() {
  p('fixture.dart:976:6 flow_implicit_call_arg_result_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_implicit_call_arg_result_string__elem();
  final r = o(a);
  sinkString(r);
}

class Fxctrl_2__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call? next;
  String get v {
    p('fixture.dart:993:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:997:7 Fxctrl_2__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1001:8 Fxctrl_2__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1005:10 Fxctrl_2__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1009:10 Fxctrl_2__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1013:10 Fxctrl_2__call.call');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:1019:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__call();
  final r = o(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:1028:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic? next;
  String get v {
    p('fixture.dart:1039:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1043:7 Fxctrl_2__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1047:8 Fxctrl_2__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1051:10 Fxctrl_2__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1055:10 Fxctrl_2__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1059:10 Fxctrl_2__generic.call');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:1065:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1071:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__generic();
  final r = o(a);
  sinkString(r);
}

class Fxctrl_2__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__file? next;
  String get v {
    p('fixture.dart:1086:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1090:7 Fxctrl_2__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1094:8 Fxctrl_2__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1098:10 Fxctrl_2__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1102:10 Fxctrl_2__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1106:10 Fxctrl_2__file.call');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1112:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1118:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure? next;
  String get v {
    p('fixture.dart:1129:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1133:7 Fxctrl_2__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1137:8 Fxctrl_2__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1141:10 Fxctrl_2__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1145:10 Fxctrl_2__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1149:10 Fxctrl_2__closure.call');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1155:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1158:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__closure();
    final r = o(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxctrl_2__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__iface? next;
  String get v {
    p('fixture.dart:1174:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1178:7 Fxctrl_2__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1182:8 Fxctrl_2__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1186:10 Fxctrl_2__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1190:10 Fxctrl_2__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1194:10 Fxctrl_2__iface.call');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1205:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__iface();
    final r = o(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1215:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fxctrl_2__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__field? next;
  String get v {
    p('fixture.dart:1227:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1231:7 Fxctrl_2__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1235:8 Fxctrl_2__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1239:10 Fxctrl_2__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1243:10 Fxctrl_2__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1247:10 Fxctrl_2__field.call');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1257:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__field();
  final r = o(a);
  sinkString(r);
}

class Fxctrl_2__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__elem? next;
  String get v {
    p('fixture.dart:1275:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1279:7 Fxctrl_2__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1283:8 Fxctrl_2__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1287:10 Fxctrl_2__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1291:10 Fxctrl_2__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1295:10 Fxctrl_2__elem.call');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1301:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__elem();
  final r = o(a);
  sinkString(r);
}

class Fxflow_implicit_call_arg_result__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_implicit_call_arg_result__mixin? next;
  int get v {
    p('fixture.dart:1318:11 Fxflow_implicit_call_arg_result__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1322:7 Fxflow_implicit_call_arg_result__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1326:8 Fxflow_implicit_call_arg_result__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1330:7 Fxflow_implicit_call_arg_result__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1334:7 Fxflow_implicit_call_arg_result__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1338:7 Fxflow_implicit_call_arg_result__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1345:8 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result__mixin();
    final r = o(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_implicit_call_arg_result__mixin() {
  p('fixture.dart:1357:6 flow_implicit_call_arg_result__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fxctrl_1__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__mixin? next;
  int get v {
    p('fixture.dart:1369:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1373:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1377:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1381:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1385:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1389:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1396:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__mixin();
    final r = o(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1408:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_implicit_call_arg_result_string__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_implicit_call_arg_result_string__mixin? next;
  String get v {
    p('fixture.dart:1420:14 Fxflow_implicit_call_arg_result_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1424:7 Fxflow_implicit_call_arg_result_string__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1428:8 Fxflow_implicit_call_arg_result_string__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1432:10 Fxflow_implicit_call_arg_result_string__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1436:10 Fxflow_implicit_call_arg_result_string__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1440:10 Fxflow_implicit_call_arg_result_string__mixin.call');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1447:8 CtxMixinSE.run');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_implicit_call_arg_result_string__mixin();
    final r = o(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_implicit_call_arg_result_string__mixin() {
  p('fixture.dart:1459:6 flow_implicit_call_arg_result_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fxctrl_2__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__mixin? next;
  String get v {
    p('fixture.dart:1471:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1475:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1479:8 Fxctrl_2__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1483:10 Fxctrl_2__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1487:10 Fxctrl_2__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1491:10 Fxctrl_2__mixin.call');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1498:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__mixin();
    final r = o(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1510:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_call_arg_result__call': flow_implicit_call_arg_result__call, 'flow_implicit_call_arg_result__generic': flow_implicit_call_arg_result__generic, 'flow_implicit_call_arg_result__file': flow_implicit_call_arg_result__file, 'flow_implicit_call_arg_result__pkg': flow_implicit_call_arg_result__pkg, 'flow_implicit_call_arg_result__closure': flow_implicit_call_arg_result__closure, 'flow_implicit_call_arg_result__iface': flow_implicit_call_arg_result__iface, 'flow_implicit_call_arg_result__field': flow_implicit_call_arg_result__field, 'flow_implicit_call_arg_result__elem': flow_implicit_call_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_implicit_call_arg_result_string__call': flow_implicit_call_arg_result_string__call, 'flow_implicit_call_arg_result_string__generic': flow_implicit_call_arg_result_string__generic, 'flow_implicit_call_arg_result_string__file': flow_implicit_call_arg_result_string__file, 'flow_implicit_call_arg_result_string__pkg': flow_implicit_call_arg_result_string__pkg, 'flow_implicit_call_arg_result_string__closure': flow_implicit_call_arg_result_string__closure, 'flow_implicit_call_arg_result_string__iface': flow_implicit_call_arg_result_string__iface, 'flow_implicit_call_arg_result_string__field': flow_implicit_call_arg_result_string__field, 'flow_implicit_call_arg_result_string__elem': flow_implicit_call_arg_result_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_implicit_call_arg_result__mixin': flow_implicit_call_arg_result__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_implicit_call_arg_result_string__mixin': flow_implicit_call_arg_result_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
