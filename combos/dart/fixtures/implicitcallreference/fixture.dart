import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_call_through_ref__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__call? next;
  int get v {
    p('fixture.dart:18:11 Fxflow_call_through_ref__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:22:7 Fxflow_call_through_ref__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:26:8 Fxflow_call_through_ref__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:30:7 Fxflow_call_through_ref__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:34:7 Fxflow_call_through_ref__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:38:7 Fxflow_call_through_ref__call.call');
    return a;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:44:6 ctxCallE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__call();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void flow_call_through_ref__call() {
  p('fixture.dart:54:6 flow_call_through_ref__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_call_through_ref__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__generic? next;
  int get v {
    p('fixture.dart:65:11 Fxflow_call_through_ref__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:69:7 Fxflow_call_through_ref__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:73:8 Fxflow_call_through_ref__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:77:7 Fxflow_call_through_ref__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:81:7 Fxflow_call_through_ref__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:85:7 Fxflow_call_through_ref__generic.call');
    return a;
  }
}

void flow_call_through_ref__generic() {
  p('fixture.dart:91:6 flow_call_through_ref__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:97:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__generic();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__file? next;
  int get v {
    p('fixture.dart:113:11 Fxflow_call_through_ref__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:117:7 Fxflow_call_through_ref__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:121:8 Fxflow_call_through_ref__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:125:7 Fxflow_call_through_ref__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:129:7 Fxflow_call_through_ref__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:133:7 Fxflow_call_through_ref__file.call');
    return a;
  }
}

void flow_call_through_ref__file() {
  p('fixture.dart:139:6 flow_call_through_ref__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_call_through_ref__pkg() {
  p('fixture.dart:145:6 flow_call_through_ref__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_call_through_ref__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__closure? next;
  int get v {
    p('fixture.dart:156:11 Fxflow_call_through_ref__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:160:7 Fxflow_call_through_ref__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:164:8 Fxflow_call_through_ref__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:168:7 Fxflow_call_through_ref__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:172:7 Fxflow_call_through_ref__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:176:7 Fxflow_call_through_ref__closure.call');
    return a;
  }
}

void flow_call_through_ref__closure() {
  p('fixture.dart:182:6 flow_call_through_ref__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:185:17 func-lit');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__closure();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  };
  ctxCl();
}

class Fxflow_call_through_ref__iface {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__iface? next;
  int get v {
    p('fixture.dart:202:11 Fxflow_call_through_ref__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:206:7 Fxflow_call_through_ref__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:210:8 Fxflow_call_through_ref__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:214:7 Fxflow_call_through_ref__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:218:7 Fxflow_call_through_ref__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:222:7 Fxflow_call_through_ref__iface.call');
    return a;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:233:8 CtxImplE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__iface();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

void flow_call_through_ref__iface() {
  p('fixture.dart:244:6 flow_call_through_ref__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_call_through_ref__field {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__field? next;
  int get v {
    p('fixture.dart:256:11 Fxflow_call_through_ref__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:260:7 Fxflow_call_through_ref__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:264:8 Fxflow_call_through_ref__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:268:7 Fxflow_call_through_ref__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:272:7 Fxflow_call_through_ref__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:276:7 Fxflow_call_through_ref__field.call');
    return a;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_call_through_ref__field() {
  p('fixture.dart:286:6 flow_call_through_ref__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__field();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__elem? next;
  int get v {
    p('fixture.dart:305:11 Fxflow_call_through_ref__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:309:7 Fxflow_call_through_ref__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:313:8 Fxflow_call_through_ref__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:317:7 Fxflow_call_through_ref__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:321:7 Fxflow_call_through_ref__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:325:7 Fxflow_call_through_ref__elem.call');
    return a;
  }
}

void flow_call_through_ref__elem() {
  p('fixture.dart:331:6 flow_call_through_ref__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__elem();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__call {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__call? next;
  int get v {
    p('fixture.dart:349:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:353:7 Fxctrl_1__call.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:357:8 Fxctrl_1__call.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:361:7 Fxctrl_1__call.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:365:7 Fxctrl_1__call.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:369:7 Fxctrl_1__call.call');
    return a;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:375:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__call();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:385:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__generic? next;
  int get v {
    p('fixture.dart:396:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:400:7 Fxctrl_1__generic.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:404:8 Fxctrl_1__generic.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:408:7 Fxctrl_1__generic.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:412:7 Fxctrl_1__generic.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:416:7 Fxctrl_1__generic.call');
    return a;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:422:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:428:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__generic();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__file {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__file? next;
  int get v {
    p('fixture.dart:444:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:448:7 Fxctrl_1__file.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:452:8 Fxctrl_1__file.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:456:7 Fxctrl_1__file.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:460:7 Fxctrl_1__file.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:464:7 Fxctrl_1__file.call');
    return a;
  }
}

void ctrl_1__file() {
  p('fixture.dart:470:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:476:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__closure? next;
  int get v {
    p('fixture.dart:487:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:491:7 Fxctrl_1__closure.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:495:8 Fxctrl_1__closure.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:499:7 Fxctrl_1__closure.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:503:7 Fxctrl_1__closure.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:507:7 Fxctrl_1__closure.call');
    return a;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:513:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:516:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__closure();
    final int Function(int) f = o;
    final r = f(a);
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
    p('fixture.dart:533:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:537:7 Fxctrl_1__iface.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:541:8 Fxctrl_1__iface.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:545:7 Fxctrl_1__iface.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:549:7 Fxctrl_1__iface.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:553:7 Fxctrl_1__iface.call');
    return a;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:564:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__iface();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:575:6 ctrl_1__iface');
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
    p('fixture.dart:587:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:591:7 Fxctrl_1__field.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:595:8 Fxctrl_1__field.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:599:7 Fxctrl_1__field.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:603:7 Fxctrl_1__field.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:607:7 Fxctrl_1__field.call');
    return a;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:617:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__field();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxctrl_1__elem {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxctrl_1__elem? next;
  int get v {
    p('fixture.dart:636:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:640:7 Fxctrl_1__elem.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:644:8 Fxctrl_1__elem.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:648:7 Fxctrl_1__elem.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:652:7 Fxctrl_1__elem.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:656:7 Fxctrl_1__elem.call');
    return a;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:662:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__elem();
  final int Function(int) f = o;
  final r = f(a);
  sink(r);
}

class Fxflow_call_through_ref_string__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__call? next;
  String get v {
    p('fixture.dart:680:14 Fxflow_call_through_ref_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:684:7 Fxflow_call_through_ref_string__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:688:8 Fxflow_call_through_ref_string__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:692:10 Fxflow_call_through_ref_string__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:696:10 Fxflow_call_through_ref_string__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:700:10 Fxflow_call_through_ref_string__call.call');
    return a;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:706:6 ctxCallSE');
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__call();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

void flow_call_through_ref_string__call() {
  p('fixture.dart:716:6 flow_call_through_ref_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_call_through_ref_string__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__generic? next;
  String get v {
    p('fixture.dart:727:14 Fxflow_call_through_ref_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:731:7 Fxflow_call_through_ref_string__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:735:8 Fxflow_call_through_ref_string__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:739:10 Fxflow_call_through_ref_string__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:743:10 Fxflow_call_through_ref_string__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:747:10 Fxflow_call_through_ref_string__generic.call');
    return a;
  }
}

void flow_call_through_ref_string__generic() {
  p('fixture.dart:753:6 flow_call_through_ref_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:759:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__generic();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxflow_call_through_ref_string__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__file? next;
  String get v {
    p('fixture.dart:775:14 Fxflow_call_through_ref_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:779:7 Fxflow_call_through_ref_string__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:783:8 Fxflow_call_through_ref_string__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:787:10 Fxflow_call_through_ref_string__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:791:10 Fxflow_call_through_ref_string__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:795:10 Fxflow_call_through_ref_string__file.call');
    return a;
  }
}

void flow_call_through_ref_string__file() {
  p('fixture.dart:801:6 flow_call_through_ref_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_call_through_ref_string__pkg() {
  p('fixture.dart:807:6 flow_call_through_ref_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_call_through_ref_string__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__closure? next;
  String get v {
    p('fixture.dart:818:14 Fxflow_call_through_ref_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:822:7 Fxflow_call_through_ref_string__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:826:8 Fxflow_call_through_ref_string__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:830:10 Fxflow_call_through_ref_string__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:834:10 Fxflow_call_through_ref_string__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:838:10 Fxflow_call_through_ref_string__closure.call');
    return a;
  }
}

void flow_call_through_ref_string__closure() {
  p('fixture.dart:844:6 flow_call_through_ref_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:847:17 func-lit');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_call_through_ref_string__closure();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  };
  ctxCl();
}

class Fxflow_call_through_ref_string__iface {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__iface? next;
  String get v {
    p('fixture.dart:864:14 Fxflow_call_through_ref_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:868:7 Fxflow_call_through_ref_string__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:872:8 Fxflow_call_through_ref_string__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:876:10 Fxflow_call_through_ref_string__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:880:10 Fxflow_call_through_ref_string__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:884:10 Fxflow_call_through_ref_string__iface.call');
    return a;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:895:8 CtxImplSE.run');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_call_through_ref_string__iface();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

void flow_call_through_ref_string__iface() {
  p('fixture.dart:906:6 flow_call_through_ref_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_call_through_ref_string__field {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__field? next;
  String get v {
    p('fixture.dart:918:14 Fxflow_call_through_ref_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:922:7 Fxflow_call_through_ref_string__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:926:8 Fxflow_call_through_ref_string__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:930:10 Fxflow_call_through_ref_string__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:934:10 Fxflow_call_through_ref_string__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:938:10 Fxflow_call_through_ref_string__field.call');
    return a;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_call_through_ref_string__field() {
  p('fixture.dart:948:6 flow_call_through_ref_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__field();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxflow_call_through_ref_string__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__elem? next;
  String get v {
    p('fixture.dart:967:14 Fxflow_call_through_ref_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:971:7 Fxflow_call_through_ref_string__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:975:8 Fxflow_call_through_ref_string__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:979:10 Fxflow_call_through_ref_string__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:983:10 Fxflow_call_through_ref_string__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:987:10 Fxflow_call_through_ref_string__elem.call');
    return a;
  }
}

void flow_call_through_ref_string__elem() {
  p('fixture.dart:993:6 flow_call_through_ref_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c20";
  final a = ctxSrc;
  final o = Fxflow_call_through_ref_string__elem();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_2__call {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__call? next;
  String get v {
    p('fixture.dart:1011:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1015:7 Fxctrl_2__call.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1019:8 Fxctrl_2__call.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1023:10 Fxctrl_2__call.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1027:10 Fxctrl_2__call.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1031:10 Fxctrl_2__call.call');
    return a;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:1037:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__call();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:1047:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__generic? next;
  String get v {
    p('fixture.dart:1058:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1062:7 Fxctrl_2__generic.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1066:8 Fxctrl_2__generic.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1070:10 Fxctrl_2__generic.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1074:10 Fxctrl_2__generic.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1078:10 Fxctrl_2__generic.call');
    return a;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:1084:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:1090:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__generic();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_2__file {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__file? next;
  String get v {
    p('fixture.dart:1106:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1110:7 Fxctrl_2__file.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1114:8 Fxctrl_2__file.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1118:10 Fxctrl_2__file.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1122:10 Fxctrl_2__file.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1126:10 Fxctrl_2__file.call');
    return a;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1132:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1138:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__closure? next;
  String get v {
    p('fixture.dart:1149:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1153:7 Fxctrl_2__closure.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1157:8 Fxctrl_2__closure.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1161:10 Fxctrl_2__closure.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1165:10 Fxctrl_2__closure.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1169:10 Fxctrl_2__closure.call');
    return a;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1175:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1178:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__closure();
    final String Function(String) f = o;
    final r = f(a);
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
    p('fixture.dart:1195:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1199:7 Fxctrl_2__iface.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1203:8 Fxctrl_2__iface.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1207:10 Fxctrl_2__iface.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1211:10 Fxctrl_2__iface.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1215:10 Fxctrl_2__iface.call');
    return a;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1226:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__iface();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1237:6 ctrl_2__iface');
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
    p('fixture.dart:1249:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1253:7 Fxctrl_2__field.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1257:8 Fxctrl_2__field.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1261:10 Fxctrl_2__field.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1265:10 Fxctrl_2__field.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1269:10 Fxctrl_2__field.call');
    return a;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1279:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__field();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxctrl_2__elem {
  String f = "";
  String h = "";
  String _v = "";
  Fxctrl_2__elem? next;
  String get v {
    p('fixture.dart:1298:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1302:7 Fxctrl_2__elem.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1306:8 Fxctrl_2__elem.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1310:10 Fxctrl_2__elem.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1314:10 Fxctrl_2__elem.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1318:10 Fxctrl_2__elem.call');
    return a;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1324:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final o = Fxctrl_2__elem();
  final String Function(String) f = o;
  final r = f(a);
  sinkString(r);
}

class Fxflow_call_through_ref__mixin {
  int f = 0;
  int h = 0;
  int _v = 0;
  Fxflow_call_through_ref__mixin? next;
  int get v {
    p('fixture.dart:1342:11 Fxflow_call_through_ref__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1346:7 Fxflow_call_through_ref__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1350:8 Fxflow_call_through_ref__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1354:7 Fxflow_call_through_ref__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1358:7 Fxflow_call_through_ref__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1362:7 Fxflow_call_through_ref__mixin.call');
    return a;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1369:8 CtxMixinE.run');
    final u = 20;
    final a = ctxSrc;
    final o = Fxflow_call_through_ref__mixin();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_call_through_ref__mixin() {
  p('fixture.dart:1382:6 flow_call_through_ref__mixin');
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
    p('fixture.dart:1394:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1398:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  void put(int a) {
    p('fixture.dart:1402:8 Fxctrl_1__mixin.put');
    h = a;
  }
  int m(int a) {
    p('fixture.dart:1406:7 Fxctrl_1__mixin.m');
    return a;
  }
  int addf(int a) {
    p('fixture.dart:1410:7 Fxctrl_1__mixin.addf');
    return f + a;
  }
  int call(int a) {
    p('fixture.dart:1414:7 Fxctrl_1__mixin.call');
    return a;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1421:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final o = Fxctrl_1__mixin();
    final int Function(int) f = o;
    final r = f(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1434:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_call_through_ref_string__mixin {
  String f = "";
  String h = "";
  String _v = "";
  Fxflow_call_through_ref_string__mixin? next;
  String get v {
    p('fixture.dart:1446:14 Fxflow_call_through_ref_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1450:7 Fxflow_call_through_ref_string__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1454:8 Fxflow_call_through_ref_string__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1458:10 Fxflow_call_through_ref_string__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1462:10 Fxflow_call_through_ref_string__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1466:10 Fxflow_call_through_ref_string__mixin.call');
    return a;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1473:8 CtxMixinSE.run');
    final u = "c20";
    final a = ctxSrc;
    final o = Fxflow_call_through_ref_string__mixin();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_call_through_ref_string__mixin() {
  p('fixture.dart:1486:6 flow_call_through_ref_string__mixin');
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
    p('fixture.dart:1498:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1502:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  void put(String a) {
    p('fixture.dart:1506:8 Fxctrl_2__mixin.put');
    h = a;
  }
  String m(String a) {
    p('fixture.dart:1510:10 Fxctrl_2__mixin.m');
    return a;
  }
  String addf(String a) {
    p('fixture.dart:1514:10 Fxctrl_2__mixin.addf');
    return f + a;
  }
  String call(String a) {
    p('fixture.dart:1518:10 Fxctrl_2__mixin.call');
    return a;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1525:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final o = Fxctrl_2__mixin();
    final String Function(String) f = o;
    final r = f(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1538:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_call_through_ref__call': flow_call_through_ref__call, 'flow_call_through_ref__generic': flow_call_through_ref__generic, 'flow_call_through_ref__file': flow_call_through_ref__file, 'flow_call_through_ref__pkg': flow_call_through_ref__pkg, 'flow_call_through_ref__closure': flow_call_through_ref__closure, 'flow_call_through_ref__iface': flow_call_through_ref__iface, 'flow_call_through_ref__field': flow_call_through_ref__field, 'flow_call_through_ref__elem': flow_call_through_ref__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_call_through_ref_string__call': flow_call_through_ref_string__call, 'flow_call_through_ref_string__generic': flow_call_through_ref_string__generic, 'flow_call_through_ref_string__file': flow_call_through_ref_string__file, 'flow_call_through_ref_string__pkg': flow_call_through_ref_string__pkg, 'flow_call_through_ref_string__closure': flow_call_through_ref_string__closure, 'flow_call_through_ref_string__iface': flow_call_through_ref_string__iface, 'flow_call_through_ref_string__field': flow_call_through_ref_string__field, 'flow_call_through_ref_string__elem': flow_call_through_ref_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_call_through_ref__mixin': flow_call_through_ref__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_call_through_ref_string__mixin': flow_call_through_ref_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
