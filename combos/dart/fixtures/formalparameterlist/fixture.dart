import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional__call(int x, {int q = -5}) {
  p('fixture.dart:13:5 mixflow_list_positional__call');
  return x + q;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__call(a, q: b);
  sink(r);
}

void flow_list_positional__call() {
  p('fixture.dart:27:6 flow_list_positional__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int mixflow_list_positional__generic(int x, {int q = -5}) {
  p('fixture.dart:33:5 mixflow_list_positional__generic');
  return x + q;
}

void flow_list_positional__generic() {
  p('fixture.dart:38:6 flow_list_positional__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:44:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__generic(a, q: b);
  sink(r);
}

int mixflow_list_positional__file(int x, {int q = -5}) {
  p('fixture.dart:54:5 mixflow_list_positional__file');
  return x + q;
}

void flow_list_positional__file() {
  p('fixture.dart:59:6 flow_list_positional__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_list_positional__pkg() {
  p('fixture.dart:65:6 flow_list_positional__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int mixflow_list_positional__closure(int x, {int q = -5}) {
  p('fixture.dart:71:5 mixflow_list_positional__closure');
  return x + q;
}

void flow_list_positional__closure() {
  p('fixture.dart:76:6 flow_list_positional__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:79:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__closure(a, q: b);
    sink(r);
  };
  ctxCl();
}

int mixflow_list_positional__iface(int x, {int q = -5}) {
  p('fixture.dart:90:5 mixflow_list_positional__iface');
  return x + q;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:100:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__iface(a, q: b);
    sink(r);
  }
}

void flow_list_positional__iface() {
  p('fixture.dart:110:6 flow_list_positional__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int mixflow_list_positional__field(int x, {int q = -5}) {
  p('fixture.dart:117:5 mixflow_list_positional__field');
  return x + q;
}

class CtxBoxE {
  int f = 0;
}

void flow_list_positional__field() {
  p('fixture.dart:126:6 flow_list_positional__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__field(a, q: b);
  sink(r);
}

int mixflow_list_positional__elem(int x, {int q = -5}) {
  p('fixture.dart:139:5 mixflow_list_positional__elem');
  return x + q;
}

void flow_list_positional__elem() {
  p('fixture.dart:144:6 flow_list_positional__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__elem(a, q: b);
  sink(r);
}

int mixctrl_1__call(int x, {int q = -5}) {
  p('fixture.dart:156:5 mixctrl_1__call');
  return x + q;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:161:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__call(a, q: b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:170:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int mixctrl_1__generic(int x, {int q = -5}) {
  p('fixture.dart:176:5 mixctrl_1__generic');
  return x + q;
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:187:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__generic(a, q: b);
  sink(r);
}

int mixctrl_1__file(int x, {int q = -5}) {
  p('fixture.dart:197:5 mixctrl_1__file');
  return x + q;
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:208:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int mixctrl_1__closure(int x, {int q = -5}) {
  p('fixture.dart:214:5 mixctrl_1__closure');
  return x + q;
}

void ctrl_1__closure() {
  p('fixture.dart:219:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:222:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__closure(a, q: b);
    sink(r);
  };
  ctxCl();
}

int mixctrl_1__iface(int x, {int q = -5}) {
  p('fixture.dart:233:5 mixctrl_1__iface');
  return x + q;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:243:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__iface(a, q: b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int mixctrl_1__field(int x, {int q = -5}) {
  p('fixture.dart:260:5 mixctrl_1__field');
  return x + q;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:269:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__field(a, q: b);
  sink(r);
}

int mixctrl_1__elem(int x, {int q = -5}) {
  p('fixture.dart:282:5 mixctrl_1__elem');
  return x + q;
}

void ctrl_1__elem() {
  p('fixture.dart:287:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__elem(a, q: b);
  sink(r);
}

String mixflow_list_positional_string__call(String x, {String q = "mark"}) {
  p('fixture.dart:299:8 mixflow_list_positional_string__call');
  return x + q;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:304:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__call(a, q: b);
  sinkString(r);
}

void flow_list_positional_string__call() {
  p('fixture.dart:313:6 flow_list_positional_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String mixflow_list_positional_string__generic(String x, {String q = "mark"}) {
  p('fixture.dart:319:8 mixflow_list_positional_string__generic');
  return x + q;
}

void flow_list_positional_string__generic() {
  p('fixture.dart:324:6 flow_list_positional_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:330:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__generic(a, q: b);
  sinkString(r);
}

String mixflow_list_positional_string__file(String x, {String q = "mark"}) {
  p('fixture.dart:340:8 mixflow_list_positional_string__file');
  return x + q;
}

void flow_list_positional_string__file() {
  p('fixture.dart:345:6 flow_list_positional_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_list_positional_string__pkg() {
  p('fixture.dart:351:6 flow_list_positional_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String mixflow_list_positional_string__closure(String x, {String q = "mark"}) {
  p('fixture.dart:357:8 mixflow_list_positional_string__closure');
  return x + q;
}

void flow_list_positional_string__closure() {
  p('fixture.dart:362:6 flow_list_positional_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:365:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r = mixflow_list_positional_string__closure(a, q: b);
    sinkString(r);
  };
  ctxCl();
}

String mixflow_list_positional_string__iface(String x, {String q = "mark"}) {
  p('fixture.dart:376:8 mixflow_list_positional_string__iface');
  return x + q;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:386:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r = mixflow_list_positional_string__iface(a, q: b);
    sinkString(r);
  }
}

void flow_list_positional_string__iface() {
  p('fixture.dart:396:6 flow_list_positional_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String mixflow_list_positional_string__field(String x, {String q = "mark"}) {
  p('fixture.dart:403:8 mixflow_list_positional_string__field');
  return x + q;
}

class CtxBoxSE {
  String f = "";
}

void flow_list_positional_string__field() {
  p('fixture.dart:412:6 flow_list_positional_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__field(a, q: b);
  sinkString(r);
}

String mixflow_list_positional_string__elem(String x, {String q = "mark"}) {
  p('fixture.dart:425:8 mixflow_list_positional_string__elem');
  return x + q;
}

void flow_list_positional_string__elem() {
  p('fixture.dart:430:6 flow_list_positional_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r = mixflow_list_positional_string__elem(a, q: b);
  sinkString(r);
}

String mixctrl_2__call(String x, {String q = "mark"}) {
  p('fixture.dart:442:8 mixctrl_2__call');
  return x + q;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:447:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__call(a, q: b);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:456:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String mixctrl_2__generic(String x, {String q = "mark"}) {
  p('fixture.dart:462:8 mixctrl_2__generic');
  return x + q;
}

void ctrl_2__generic() {
  p('fixture.dart:467:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:473:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__generic(a, q: b);
  sinkString(r);
}

String mixctrl_2__file(String x, {String q = "mark"}) {
  p('fixture.dart:483:8 mixctrl_2__file');
  return x + q;
}

void ctrl_2__file() {
  p('fixture.dart:488:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:494:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String mixctrl_2__closure(String x, {String q = "mark"}) {
  p('fixture.dart:500:8 mixctrl_2__closure');
  return x + q;
}

void ctrl_2__closure() {
  p('fixture.dart:505:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:508:17 func-lit');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r = mixctrl_2__closure(a, q: b);
    sinkString(r);
  };
  ctxCl();
}

String mixctrl_2__iface(String x, {String q = "mark"}) {
  p('fixture.dart:519:8 mixctrl_2__iface');
  return x + q;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:529:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r = mixctrl_2__iface(a, q: b);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:539:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String mixctrl_2__field(String x, {String q = "mark"}) {
  p('fixture.dart:546:8 mixctrl_2__field');
  return x + q;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:555:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__field(a, q: b);
  sinkString(r);
}

String mixctrl_2__elem(String x, {String q = "mark"}) {
  p('fixture.dart:568:8 mixctrl_2__elem');
  return x + q;
}

void ctrl_2__elem() {
  p('fixture.dart:573:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r = mixctrl_2__elem(a, q: b);
  sinkString(r);
}

int mixflow_list_positional__mixin(int x, {int q = -5}) {
  p('fixture.dart:585:5 mixflow_list_positional__mixin');
  return x + q;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:591:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r = mixflow_list_positional__mixin(a, q: b);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_list_positional__mixin() {
  p('fixture.dart:603:6 flow_list_positional__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int mixctrl_1__mixin(int x, {int q = -5}) {
  p('fixture.dart:610:5 mixctrl_1__mixin');
  return x + q;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:616:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r = mixctrl_1__mixin(a, q: b);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:628:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String mixflow_list_positional_string__mixin(String x, {String q = "mark"}) {
  p('fixture.dart:635:8 mixflow_list_positional_string__mixin');
  return x + q;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:641:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r = mixflow_list_positional_string__mixin(a, q: b);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_list_positional_string__mixin() {
  p('fixture.dart:653:6 flow_list_positional_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String mixctrl_2__mixin(String x, {String q = "mark"}) {
  p('fixture.dart:660:8 mixctrl_2__mixin');
  return x + q;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:666:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r = mixctrl_2__mixin(a, q: b);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:678:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional__call': flow_list_positional__call, 'flow_list_positional__generic': flow_list_positional__generic, 'flow_list_positional__file': flow_list_positional__file, 'flow_list_positional__pkg': flow_list_positional__pkg, 'flow_list_positional__closure': flow_list_positional__closure, 'flow_list_positional__iface': flow_list_positional__iface, 'flow_list_positional__field': flow_list_positional__field, 'flow_list_positional__elem': flow_list_positional__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_list_positional_string__call': flow_list_positional_string__call, 'flow_list_positional_string__generic': flow_list_positional_string__generic, 'flow_list_positional_string__file': flow_list_positional_string__file, 'flow_list_positional_string__pkg': flow_list_positional_string__pkg, 'flow_list_positional_string__closure': flow_list_positional_string__closure, 'flow_list_positional_string__iface': flow_list_positional_string__iface, 'flow_list_positional_string__field': flow_list_positional_string__field, 'flow_list_positional_string__elem': flow_list_positional_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_list_positional__mixin': flow_list_positional__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_list_positional_string__mixin': flow_list_positional_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
