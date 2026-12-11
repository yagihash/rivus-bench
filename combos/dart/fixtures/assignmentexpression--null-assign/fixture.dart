import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fnflow_kept__call {
  int? _n;
  int? get n {
    p('fixture.dart:15:12 Fnflow_kept__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:19:7 Fnflow_kept__call.n');
    _n = x;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:25:6 ctxCallE');
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_kept__call() {
  p('fixture.dart:38:6 flow_kept__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Fnflow_kept__generic {
  int? _n;
  int? get n {
    p('fixture.dart:46:12 Fnflow_kept__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:50:7 Fnflow_kept__generic.n');
    _n = x;
  }
}

void flow_kept__generic() {
  p('fixture.dart:56:6 flow_kept__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept__file {
  int? _n;
  int? get n {
    p('fixture.dart:78:12 Fnflow_kept__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:82:7 Fnflow_kept__file.n');
    _n = x;
  }
}

void flow_kept__file() {
  p('fixture.dart:88:6 flow_kept__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_kept__pkg() {
  p('fixture.dart:94:6 flow_kept__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Fnflow_kept__closure {
  int? _n;
  int? get n {
    p('fixture.dart:102:12 Fnflow_kept__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:106:7 Fnflow_kept__closure.n');
    _n = x;
  }
}

void flow_kept__closure() {
  p('fixture.dart:112:6 flow_kept__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnflow_kept__iface {
  int? _n;
  int? get n {
    p('fixture.dart:132:12 Fnflow_kept__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:136:7 Fnflow_kept__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:147:8 CtxImplE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void flow_kept__iface() {
  p('fixture.dart:161:6 flow_kept__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Fnflow_kept__field {
  int? _n;
  int? get n {
    p('fixture.dart:170:12 Fnflow_kept__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:174:7 Fnflow_kept__field.n');
    _n = x;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_kept__field() {
  p('fixture.dart:184:6 flow_kept__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept__elem {
  int? _n;
  int? get n {
    p('fixture.dart:203:12 Fnflow_kept__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:207:7 Fnflow_kept__elem.n');
    _n = x;
  }
}

void flow_kept__elem() {
  p('fixture.dart:213:6 flow_kept__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final o = Fnflow_kept__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__call {
  int? _n;
  int? get n {
    p('fixture.dart:231:12 Fnflow_cond__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:235:7 Fnflow_cond__call.n');
    _n = x;
  }
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:241:6 ctxCallI');
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void flow_cond__call() {
  p('fixture.dart:254:6 flow_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Fnflow_cond__generic {
  int? _n;
  int? get n {
    p('fixture.dart:262:12 Fnflow_cond__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:266:7 Fnflow_cond__generic.n');
    _n = x;
  }
}

void flow_cond__generic() {
  p('fixture.dart:272:6 flow_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:278:6 ctxGenI');
  final int ctxSrc = ctxP;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__file {
  int? _n;
  int? get n {
    p('fixture.dart:294:12 Fnflow_cond__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:298:7 Fnflow_cond__file.n');
    _n = x;
  }
}

void flow_cond__file() {
  p('fixture.dart:304:6 flow_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_cond__pkg() {
  p('fixture.dart:310:6 flow_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

class Fnflow_cond__closure {
  int? _n;
  int? get n {
    p('fixture.dart:318:12 Fnflow_cond__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:322:7 Fnflow_cond__closure.n');
    _n = x;
  }
}

void flow_cond__closure() {
  p('fixture.dart:328:6 flow_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnflow_cond__iface {
  int? _n;
  int? get n {
    p('fixture.dart:348:12 Fnflow_cond__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:352:7 Fnflow_cond__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:363:8 CtxImplI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void flow_cond__iface() {
  p('fixture.dart:377:6 flow_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Fnflow_cond__field {
  int? _n;
  int? get n {
    p('fixture.dart:386:12 Fnflow_cond__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:390:7 Fnflow_cond__field.n');
    _n = x;
  }
}

class CtxBoxI {
  int f = 0;
}

void flow_cond__field() {
  p('fixture.dart:400:6 flow_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_cond__elem {
  int? _n;
  int? get n {
    p('fixture.dart:419:12 Fnflow_cond__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:423:7 Fnflow_cond__elem.n');
    _n = x;
  }
}

void flow_cond__elem() {
  p('fixture.dart:429:6 flow_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = ctxSrc;
  final u = 40;
  final a = 10;
  final b = 20;
  final o = Fnflow_cond__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__call {
  int? _n;
  int? get n {
    p('fixture.dart:447:12 Fnctrl_1__call.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:451:7 Fnctrl_1__call.n');
    _n = x;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:457:6 ctxCallC');
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

void ctrl_1__call() {
  p('fixture.dart:470:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Fnctrl_1__generic {
  int? _n;
  int? get n {
    p('fixture.dart:478:12 Fnctrl_1__generic.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:482:7 Fnctrl_1__generic.n');
    _n = x;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:488:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:494:6 ctxGenC');
  final int ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__file {
  int? _n;
  int? get n {
    p('fixture.dart:510:12 Fnctrl_1__file.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:514:7 Fnctrl_1__file.n');
    _n = x;
  }
}

void ctrl_1__file() {
  p('fixture.dart:520:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:526:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Fnctrl_1__closure {
  int? _n;
  int? get n {
    p('fixture.dart:534:12 Fnctrl_1__closure.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:538:7 Fnctrl_1__closure.n');
    _n = x;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:544:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:547:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  };
  ctxCl();
}

class Fnctrl_1__iface {
  int? _n;
  int? get n {
    p('fixture.dart:564:12 Fnctrl_1__iface.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:568:7 Fnctrl_1__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:579:8 CtxImplC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:593:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Fnctrl_1__field {
  int? _n;
  int? get n {
    p('fixture.dart:602:12 Fnctrl_1__field.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:606:7 Fnctrl_1__field.n');
    _n = x;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:616:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnctrl_1__elem {
  int? _n;
  int? get n {
    p('fixture.dart:635:12 Fnctrl_1__elem.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:639:7 Fnctrl_1__elem.n');
    _n = x;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:645:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final o = Fnctrl_1__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sink(o.n ?? 0);
}

class Fnflow_kept_string__call {
  String? _n;
  String? get n {
    p('fixture.dart:663:15 Fnflow_kept_string__call.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:667:7 Fnflow_kept_string__call.n');
    _n = x;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:673:6 ctxCallSE');
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

void flow_kept_string__call() {
  p('fixture.dart:686:6 flow_kept_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Fnflow_kept_string__generic {
  String? _n;
  String? get n {
    p('fixture.dart:694:15 Fnflow_kept_string__generic.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:698:7 Fnflow_kept_string__generic.n');
    _n = x;
  }
}

void flow_kept_string__generic() {
  p('fixture.dart:704:6 flow_kept_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:710:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnflow_kept_string__file {
  String? _n;
  String? get n {
    p('fixture.dart:726:15 Fnflow_kept_string__file.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:730:7 Fnflow_kept_string__file.n');
    _n = x;
  }
}

void flow_kept_string__file() {
  p('fixture.dart:736:6 flow_kept_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_kept_string__pkg() {
  p('fixture.dart:742:6 flow_kept_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Fnflow_kept_string__closure {
  String? _n;
  String? get n {
    p('fixture.dart:750:15 Fnflow_kept_string__closure.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:754:7 Fnflow_kept_string__closure.n');
    _n = x;
  }
}

void flow_kept_string__closure() {
  p('fixture.dart:760:6 flow_kept_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:763:17 func-lit');
    final c = 30;
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final o = Fnflow_kept_string__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  };
  ctxCl();
}

class Fnflow_kept_string__iface {
  String? _n;
  String? get n {
    p('fixture.dart:780:15 Fnflow_kept_string__iface.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:784:7 Fnflow_kept_string__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:795:8 CtxImplSE.run');
    final c = 30;
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final o = Fnflow_kept_string__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

void flow_kept_string__iface() {
  p('fixture.dart:809:6 flow_kept_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Fnflow_kept_string__field {
  String? _n;
  String? get n {
    p('fixture.dart:818:15 Fnflow_kept_string__field.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:822:7 Fnflow_kept_string__field.n');
    _n = x;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_kept_string__field() {
  p('fixture.dart:832:6 flow_kept_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnflow_kept_string__elem {
  String? _n;
  String? get n {
    p('fixture.dart:851:15 Fnflow_kept_string__elem.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:855:7 Fnflow_kept_string__elem.n');
    _n = x;
  }
}

void flow_kept_string__elem() {
  p('fixture.dart:861:6 flow_kept_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final o = Fnflow_kept_string__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_2__call {
  String? _n;
  String? get n {
    p('fixture.dart:879:15 Fnctrl_2__call.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:883:7 Fnctrl_2__call.n');
    _n = x;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:889:6 ctxCallSC');
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__call();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

void ctrl_2__call() {
  p('fixture.dart:902:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Fnctrl_2__generic {
  String? _n;
  String? get n {
    p('fixture.dart:910:15 Fnctrl_2__generic.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:914:7 Fnctrl_2__generic.n');
    _n = x;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:920:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:926:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__generic();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_2__file {
  String? _n;
  String? get n {
    p('fixture.dart:942:15 Fnctrl_2__file.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:946:7 Fnctrl_2__file.n');
    _n = x;
  }
}

void ctrl_2__file() {
  p('fixture.dart:952:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:958:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Fnctrl_2__closure {
  String? _n;
  String? get n {
    p('fixture.dart:966:15 Fnctrl_2__closure.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:970:7 Fnctrl_2__closure.n');
    _n = x;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:976:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:979:17 func-lit');
    final c = 30;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fnctrl_2__closure();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  };
  ctxCl();
}

class Fnctrl_2__iface {
  String? _n;
  String? get n {
    p('fixture.dart:996:15 Fnctrl_2__iface.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:1000:7 Fnctrl_2__iface.n');
    _n = x;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:1011:8 CtxImplSC.run');
    final c = 30;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fnctrl_2__iface();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

void ctrl_2__iface() {
  p('fixture.dart:1025:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Fnctrl_2__field {
  String? _n;
  String? get n {
    p('fixture.dart:1034:15 Fnctrl_2__field.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:1038:7 Fnctrl_2__field.n');
    _n = x;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:1048:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__field();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnctrl_2__elem {
  String? _n;
  String? get n {
    p('fixture.dart:1067:15 Fnctrl_2__elem.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:1071:7 Fnctrl_2__elem.n');
    _n = x;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:1077:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final c = 30;
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final o = Fnctrl_2__elem();
  final n = c >= 0 && d() ? a : null;
  o.n = n;
  o.n ??= b;
  sinkString(o.n ?? "");
}

class Fnflow_kept__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:1095:12 Fnflow_kept__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:1099:7 Fnflow_kept__mixin.n');
    _n = x;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:1106:8 CtxMixinE.run');
    final c = 30;
    final u = 40;
    final a = ctxSrc;
    final b = 20;
    final o = Fnflow_kept__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class CtxHostE with CtxMixinE {}

void flow_kept__mixin() {
  p('fixture.dart:1122:6 flow_kept__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Fnflow_cond__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:1131:12 Fnflow_cond__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:1135:7 Fnflow_cond__mixin.n');
    _n = x;
  }
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:1142:8 CtxMixinI.run');
    final c = ctxSrc;
    final u = 40;
    final a = 10;
    final b = 20;
    final o = Fnflow_cond__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class CtxHostI with CtxMixinI {}

void flow_cond__mixin() {
  p('fixture.dart:1158:6 flow_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

class Fnctrl_1__mixin {
  int? _n;
  int? get n {
    p('fixture.dart:1167:12 Fnctrl_1__mixin.n');
    return _n;
  }
  set n(int? x) {
    p('fixture.dart:1171:7 Fnctrl_1__mixin.n');
    _n = x;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:1178:8 CtxMixinC.run');
    final c = 30;
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final o = Fnctrl_1__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sink(o.n ?? 0);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:1194:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Fnflow_kept_string__mixin {
  String? _n;
  String? get n {
    p('fixture.dart:1203:15 Fnflow_kept_string__mixin.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:1207:7 Fnflow_kept_string__mixin.n');
    _n = x;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:1214:8 CtxMixinSE.run');
    final c = 30;
    final u = "c40";
    final a = ctxSrc;
    final b = "c20";
    final o = Fnflow_kept_string__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_kept_string__mixin() {
  p('fixture.dart:1230:6 flow_kept_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Fnctrl_2__mixin {
  String? _n;
  String? get n {
    p('fixture.dart:1239:15 Fnctrl_2__mixin.n');
    return _n;
  }
  set n(String? x) {
    p('fixture.dart:1243:7 Fnctrl_2__mixin.n');
    _n = x;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1250:8 CtxMixinSC.run');
    final c = 30;
    final u = ctxSrc;
    final a = "c10";
    final b = "c20";
    final o = Fnctrl_2__mixin();
    final n = c >= 0 && d() ? a : null;
    o.n = n;
    o.n ??= b;
    sinkString(o.n ?? "");
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1266:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_kept__call': flow_kept__call, 'flow_kept__generic': flow_kept__generic, 'flow_kept__file': flow_kept__file, 'flow_kept__pkg': flow_kept__pkg, 'flow_kept__closure': flow_kept__closure, 'flow_kept__iface': flow_kept__iface, 'flow_kept__field': flow_kept__field, 'flow_kept__elem': flow_kept__elem, 'flow_cond__call': flow_cond__call, 'flow_cond__generic': flow_cond__generic, 'flow_cond__file': flow_cond__file, 'flow_cond__pkg': flow_cond__pkg, 'flow_cond__closure': flow_cond__closure, 'flow_cond__iface': flow_cond__iface, 'flow_cond__field': flow_cond__field, 'flow_cond__elem': flow_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_kept_string__call': flow_kept_string__call, 'flow_kept_string__generic': flow_kept_string__generic, 'flow_kept_string__file': flow_kept_string__file, 'flow_kept_string__pkg': flow_kept_string__pkg, 'flow_kept_string__closure': flow_kept_string__closure, 'flow_kept_string__iface': flow_kept_string__iface, 'flow_kept_string__field': flow_kept_string__field, 'flow_kept_string__elem': flow_kept_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_kept__mixin': flow_kept__mixin, 'flow_cond__mixin': flow_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_kept_string__mixin': flow_kept_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
