import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fxflow_prefixed_field__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:17:11 Fxflow_prefixed_field__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:21:7 Fxflow_prefixed_field__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:25:18 Fxflow_prefixed_field__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:29:14 Fxflow_prefixed_field__call.s');
    _s = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:35:6 ctxCallE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__call();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__call.s;
  sink(x + y + z);
}

void flow_prefixed_field__call() {
  p('fixture.dart:51:6 flow_prefixed_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fxflow_prefixed_field__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:61:11 Fxflow_prefixed_field__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:65:7 Fxflow_prefixed_field__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:69:18 Fxflow_prefixed_field__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:73:14 Fxflow_prefixed_field__generic.s');
    _s = x;
  }
}

void flow_prefixed_field__generic() {
  p('fixture.dart:79:6 flow_prefixed_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:85:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__generic();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__generic.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:106:11 Fxflow_prefixed_field__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:110:7 Fxflow_prefixed_field__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:114:18 Fxflow_prefixed_field__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:118:14 Fxflow_prefixed_field__file.s');
    _s = x;
  }
}

void flow_prefixed_field__file() {
  p('fixture.dart:124:6 flow_prefixed_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_prefixed_field__pkg() {
  p('fixture.dart:130:6 flow_prefixed_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fxflow_prefixed_field__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:140:11 Fxflow_prefixed_field__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:144:7 Fxflow_prefixed_field__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:148:18 Fxflow_prefixed_field__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:152:14 Fxflow_prefixed_field__closure.s');
    _s = x;
  }
}

void flow_prefixed_field__closure() {
  p('fixture.dart:158:6 flow_prefixed_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:161:17 func-lit');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__closure();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__closure.s;
    sink(x + y + z);
  };
  ctxCl();
}

class Fxflow_prefixed_field__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:183:11 Fxflow_prefixed_field__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:187:7 Fxflow_prefixed_field__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:191:18 Fxflow_prefixed_field__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:195:14 Fxflow_prefixed_field__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:206:8 CtxImplE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__iface();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__iface.s;
    sink(x + y + z);
  }
}

void flow_prefixed_field__iface() {
  p('fixture.dart:223:6 flow_prefixed_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fxflow_prefixed_field__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:234:11 Fxflow_prefixed_field__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:238:7 Fxflow_prefixed_field__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:242:18 Fxflow_prefixed_field__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:246:14 Fxflow_prefixed_field__field.s');
    _s = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_prefixed_field__field() {
  p('fixture.dart:256:6 flow_prefixed_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__field();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__field.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__field.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:280:11 Fxflow_prefixed_field__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:284:7 Fxflow_prefixed_field__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:288:18 Fxflow_prefixed_field__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:292:14 Fxflow_prefixed_field__elem.s');
    _s = x;
  }
}

void flow_prefixed_field__elem() {
  p('fixture.dart:298:6 flow_prefixed_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__elem();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__elem.s;
  sink(x + y + z);
}

class Fxctrl_1__call {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:321:11 Fxctrl_1__call.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:325:7 Fxctrl_1__call.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:329:18 Fxctrl_1__call.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:333:14 Fxctrl_1__call.s');
    _s = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:339:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__call();
  o.f = a;
  o.v = b;
  Fxctrl_1__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__call.s;
  sink(x + y + z);
}

void ctrl_1__call() {
  p('fixture.dart:355:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fxctrl_1__generic {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:365:11 Fxctrl_1__generic.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:369:7 Fxctrl_1__generic.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:373:18 Fxctrl_1__generic.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:377:14 Fxctrl_1__generic.s');
    _s = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:383:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:389:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__generic();
  o.f = a;
  o.v = b;
  Fxctrl_1__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__generic.s;
  sink(x + y + z);
}

class Fxctrl_1__file {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:410:11 Fxctrl_1__file.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:414:7 Fxctrl_1__file.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:418:18 Fxctrl_1__file.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:422:14 Fxctrl_1__file.s');
    _s = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:428:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:434:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fxctrl_1__closure {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:444:11 Fxctrl_1__closure.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:448:7 Fxctrl_1__closure.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:452:18 Fxctrl_1__closure.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:456:14 Fxctrl_1__closure.s');
    _s = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:462:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:465:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__closure();
    o.f = a;
    o.v = b;
    Fxctrl_1__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__closure.s;
    sink(x + y + z);
  };
  ctxCl();
}

class Fxctrl_1__iface {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:487:11 Fxctrl_1__iface.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:491:7 Fxctrl_1__iface.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:495:18 Fxctrl_1__iface.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:499:14 Fxctrl_1__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:510:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__iface();
    o.f = a;
    o.v = b;
    Fxctrl_1__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__iface.s;
    sink(x + y + z);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:527:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fxctrl_1__field {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:538:11 Fxctrl_1__field.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:542:7 Fxctrl_1__field.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:546:18 Fxctrl_1__field.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:550:14 Fxctrl_1__field.s');
    _s = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:560:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__field();
  o.f = a;
  o.v = b;
  Fxctrl_1__field.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__field.s;
  sink(x + y + z);
}

class Fxctrl_1__elem {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:584:11 Fxctrl_1__elem.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:588:7 Fxctrl_1__elem.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:592:18 Fxctrl_1__elem.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:596:14 Fxctrl_1__elem.s');
    _s = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:602:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__elem();
  o.f = a;
  o.v = b;
  Fxctrl_1__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__elem.s;
  sink(x + y + z);
}

class Fxflow_prefixed_field_string__call {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:625:14 Fxflow_prefixed_field_string__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:629:7 Fxflow_prefixed_field_string__call.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:633:21 Fxflow_prefixed_field_string__call.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:637:14 Fxflow_prefixed_field_string__call.s');
    _s = x;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:643:6 ctxCallSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__call();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__call.s;
  sinkString(x + y + z);
}

void flow_prefixed_field_string__call() {
  p('fixture.dart:659:6 flow_prefixed_field_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fxflow_prefixed_field_string__generic {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:669:14 Fxflow_prefixed_field_string__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:673:7 Fxflow_prefixed_field_string__generic.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:677:21 Fxflow_prefixed_field_string__generic.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:681:14 Fxflow_prefixed_field_string__generic.s');
    _s = x;
  }
}

void flow_prefixed_field_string__generic() {
  p('fixture.dart:687:6 flow_prefixed_field_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:693:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__generic();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__generic.s;
  sinkString(x + y + z);
}

class Fxflow_prefixed_field_string__file {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:714:14 Fxflow_prefixed_field_string__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:718:7 Fxflow_prefixed_field_string__file.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:722:21 Fxflow_prefixed_field_string__file.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:726:14 Fxflow_prefixed_field_string__file.s');
    _s = x;
  }
}

void flow_prefixed_field_string__file() {
  p('fixture.dart:732:6 flow_prefixed_field_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_prefixed_field_string__pkg() {
  p('fixture.dart:738:6 flow_prefixed_field_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fxflow_prefixed_field_string__closure {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:748:14 Fxflow_prefixed_field_string__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:752:7 Fxflow_prefixed_field_string__closure.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:756:21 Fxflow_prefixed_field_string__closure.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:760:14 Fxflow_prefixed_field_string__closure.s');
    _s = x;
  }
}

void flow_prefixed_field_string__closure() {
  p('fixture.dart:766:6 flow_prefixed_field_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:769:17 func-lit');
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final c = "c30";
    final o = Fxflow_prefixed_field_string__closure();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field_string__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field_string__closure.s;
    sinkString(x + y + z);
  };
  ctxCl();
}

class Fxflow_prefixed_field_string__iface {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:791:14 Fxflow_prefixed_field_string__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:795:7 Fxflow_prefixed_field_string__iface.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:799:21 Fxflow_prefixed_field_string__iface.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:803:14 Fxflow_prefixed_field_string__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:814:8 CtxImplSE.run');
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final c = "c30";
    final o = Fxflow_prefixed_field_string__iface();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field_string__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field_string__iface.s;
    sinkString(x + y + z);
  }
}

void flow_prefixed_field_string__iface() {
  p('fixture.dart:831:6 flow_prefixed_field_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fxflow_prefixed_field_string__field {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:842:14 Fxflow_prefixed_field_string__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:846:7 Fxflow_prefixed_field_string__field.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:850:21 Fxflow_prefixed_field_string__field.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:854:14 Fxflow_prefixed_field_string__field.s');
    _s = x;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_prefixed_field_string__field() {
  p('fixture.dart:864:6 flow_prefixed_field_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__field();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__field.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__field.s;
  sinkString(x + y + z);
}

class Fxflow_prefixed_field_string__elem {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:888:14 Fxflow_prefixed_field_string__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:892:7 Fxflow_prefixed_field_string__elem.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:896:21 Fxflow_prefixed_field_string__elem.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:900:14 Fxflow_prefixed_field_string__elem.s');
    _s = x;
  }
}

void flow_prefixed_field_string__elem() {
  p('fixture.dart:906:6 flow_prefixed_field_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final c = "c30";
  final o = Fxflow_prefixed_field_string__elem();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field_string__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field_string__elem.s;
  sinkString(x + y + z);
}

class Fxctrl_2__call {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:929:14 Fxctrl_2__call.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:933:7 Fxctrl_2__call.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:937:21 Fxctrl_2__call.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:941:14 Fxctrl_2__call.s');
    _s = x;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:947:6 ctxCallSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__call();
  o.f = a;
  o.v = b;
  Fxctrl_2__call.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__call.s;
  sinkString(x + y + z);
}

void ctrl_2__call() {
  p('fixture.dart:963:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fxctrl_2__generic {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:973:14 Fxctrl_2__generic.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:977:7 Fxctrl_2__generic.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:981:21 Fxctrl_2__generic.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:985:14 Fxctrl_2__generic.s');
    _s = x;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:991:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:997:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__generic();
  o.f = a;
  o.v = b;
  Fxctrl_2__generic.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__generic.s;
  sinkString(x + y + z);
}

class Fxctrl_2__file {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1018:14 Fxctrl_2__file.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1022:7 Fxctrl_2__file.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1026:21 Fxctrl_2__file.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1030:14 Fxctrl_2__file.s');
    _s = x;
  }
}

void ctrl_2__file() {
  p('fixture.dart:1036:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:1042:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fxctrl_2__closure {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1052:14 Fxctrl_2__closure.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1056:7 Fxctrl_2__closure.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1060:21 Fxctrl_2__closure.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1064:14 Fxctrl_2__closure.s');
    _s = x;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:1070:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:1073:17 func-lit');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final c = "c30";
    final o = Fxctrl_2__closure();
    o.f = a;
    o.v = b;
    Fxctrl_2__closure.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_2__closure.s;
    sinkString(x + y + z);
  };
  ctxCl();
}

class Fxctrl_2__iface {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1095:14 Fxctrl_2__iface.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1099:7 Fxctrl_2__iface.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1103:21 Fxctrl_2__iface.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1107:14 Fxctrl_2__iface.s');
    _s = x;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1118:8 CtxImplSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final c = "c30";
    final o = Fxctrl_2__iface();
    o.f = a;
    o.v = b;
    Fxctrl_2__iface.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_2__iface.s;
    sinkString(x + y + z);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1135:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fxctrl_2__field {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1146:14 Fxctrl_2__field.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1150:7 Fxctrl_2__field.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1154:21 Fxctrl_2__field.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1158:14 Fxctrl_2__field.s');
    _s = x;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1168:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__field();
  o.f = a;
  o.v = b;
  Fxctrl_2__field.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__field.s;
  sinkString(x + y + z);
}

class Fxctrl_2__elem {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1192:14 Fxctrl_2__elem.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1196:7 Fxctrl_2__elem.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1200:21 Fxctrl_2__elem.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1204:14 Fxctrl_2__elem.s');
    _s = x;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1210:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final c = "c30";
  final o = Fxctrl_2__elem();
  o.f = a;
  o.v = b;
  Fxctrl_2__elem.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_2__elem.s;
  sinkString(x + y + z);
}

class Fxflow_prefixed_field__mixin {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:1233:11 Fxflow_prefixed_field__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1237:7 Fxflow_prefixed_field__mixin.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:1241:18 Fxflow_prefixed_field__mixin.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:1245:14 Fxflow_prefixed_field__mixin.s');
    _s = x;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1252:8 CtxMixinE.run');
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final c = 30;
    final o = Fxflow_prefixed_field__mixin();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field__mixin.s;
    sink(x + y + z);
  }
}

class CtxHostE with CtxMixinE {}

void flow_prefixed_field__mixin() {
  p('fixture.dart:1271:6 flow_prefixed_field__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fxctrl_1__mixin {
  int f = 0;
  int _v = 0;
  static int _s = 0;
  int get v {
    p('fixture.dart:1282:11 Fxctrl_1__mixin.v');
    return _v;
  }
  set v(int x) {
    p('fixture.dart:1286:7 Fxctrl_1__mixin.v');
    _v = x;
  }
  static int get s {
    p('fixture.dart:1290:18 Fxctrl_1__mixin.s');
    return _s;
  }
  static set s(int x) {
    p('fixture.dart:1294:14 Fxctrl_1__mixin.s');
    _s = x;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1301:8 CtxMixinC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final c = 30;
    final o = Fxctrl_1__mixin();
    o.f = a;
    o.v = b;
    Fxctrl_1__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_1__mixin.s;
    sink(x + y + z);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1320:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fxflow_prefixed_field_string__mixin {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1331:14 Fxflow_prefixed_field_string__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1335:7 Fxflow_prefixed_field_string__mixin.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1339:21 Fxflow_prefixed_field_string__mixin.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1343:14 Fxflow_prefixed_field_string__mixin.s');
    _s = x;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1350:8 CtxMixinSE.run');
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final c = "c30";
    final o = Fxflow_prefixed_field_string__mixin();
    o.f = a;
    o.v = b;
    Fxflow_prefixed_field_string__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxflow_prefixed_field_string__mixin.s;
    sinkString(x + y + z);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_prefixed_field_string__mixin() {
  p('fixture.dart:1369:6 flow_prefixed_field_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fxctrl_2__mixin {
  String f = "";
  String _v = "";
  static String _s = "";
  String get v {
    p('fixture.dart:1380:14 Fxctrl_2__mixin.v');
    return _v;
  }
  set v(String x) {
    p('fixture.dart:1384:7 Fxctrl_2__mixin.v');
    _v = x;
  }
  static String get s {
    p('fixture.dart:1388:21 Fxctrl_2__mixin.s');
    return _s;
  }
  static set s(String x) {
    p('fixture.dart:1392:14 Fxctrl_2__mixin.s');
    _s = x;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1399:8 CtxMixinSC.run');
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final c = "c30";
    final o = Fxctrl_2__mixin();
    o.f = a;
    o.v = b;
    Fxctrl_2__mixin.s = c;
    final x = o.f;
    final y = o.v;
    final z = Fxctrl_2__mixin.s;
    sinkString(x + y + z);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1418:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_prefixed_field__call': flow_prefixed_field__call, 'flow_prefixed_field__generic': flow_prefixed_field__generic, 'flow_prefixed_field__file': flow_prefixed_field__file, 'flow_prefixed_field__pkg': flow_prefixed_field__pkg, 'flow_prefixed_field__closure': flow_prefixed_field__closure, 'flow_prefixed_field__iface': flow_prefixed_field__iface, 'flow_prefixed_field__field': flow_prefixed_field__field, 'flow_prefixed_field__elem': flow_prefixed_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_prefixed_field_string__call': flow_prefixed_field_string__call, 'flow_prefixed_field_string__generic': flow_prefixed_field_string__generic, 'flow_prefixed_field_string__file': flow_prefixed_field_string__file, 'flow_prefixed_field_string__pkg': flow_prefixed_field_string__pkg, 'flow_prefixed_field_string__closure': flow_prefixed_field_string__closure, 'flow_prefixed_field_string__iface': flow_prefixed_field_string__iface, 'flow_prefixed_field_string__field': flow_prefixed_field_string__field, 'flow_prefixed_field_string__elem': flow_prefixed_field_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_prefixed_field__mixin': flow_prefixed_field__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_prefixed_field_string__mixin': flow_prefixed_field_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
