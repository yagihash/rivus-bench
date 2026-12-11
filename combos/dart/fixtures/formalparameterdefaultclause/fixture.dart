import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int growflow_default_kept_arg__call(int x, [int y = -5]) {
  p('fixture.dart:13:5 growflow_default_kept_arg__call');
  return x + y;
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:18:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__call(a);
  final r2 = growflow_default_kept_arg__call(-5, b);
  final r = r1 + r2;
  sink(r);
}

void flow_default_kept_arg__call() {
  p('fixture.dart:29:6 flow_default_kept_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

int growflow_default_kept_arg__generic(int x, [int y = -5]) {
  p('fixture.dart:35:5 growflow_default_kept_arg__generic');
  return x + y;
}

void flow_default_kept_arg__generic() {
  p('fixture.dart:40:6 flow_default_kept_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:46:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__generic(a);
  final r2 = growflow_default_kept_arg__generic(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growflow_default_kept_arg__file(int x, [int y = -5]) {
  p('fixture.dart:58:5 growflow_default_kept_arg__file');
  return x + y;
}

void flow_default_kept_arg__file() {
  p('fixture.dart:63:6 flow_default_kept_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_default_kept_arg__pkg() {
  p('fixture.dart:69:6 flow_default_kept_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

int growflow_default_kept_arg__closure(int x, [int y = -5]) {
  p('fixture.dart:75:5 growflow_default_kept_arg__closure');
  return x + y;
}

void flow_default_kept_arg__closure() {
  p('fixture.dart:80:6 flow_default_kept_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:83:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__closure(a);
    final r2 = growflow_default_kept_arg__closure(-5, b);
    final r = r1 + r2;
    sink(r);
  };
  ctxCl();
}

int growflow_default_kept_arg__iface(int x, [int y = -5]) {
  p('fixture.dart:96:5 growflow_default_kept_arg__iface');
  return x + y;
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:106:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__iface(a);
    final r2 = growflow_default_kept_arg__iface(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

void flow_default_kept_arg__iface() {
  p('fixture.dart:118:6 flow_default_kept_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

int growflow_default_kept_arg__field(int x, [int y = -5]) {
  p('fixture.dart:125:5 growflow_default_kept_arg__field');
  return x + y;
}

class CtxBoxE {
  int f = 0;
}

void flow_default_kept_arg__field() {
  p('fixture.dart:134:6 flow_default_kept_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__field(a);
  final r2 = growflow_default_kept_arg__field(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growflow_default_kept_arg__elem(int x, [int y = -5]) {
  p('fixture.dart:149:5 growflow_default_kept_arg__elem');
  return x + y;
}

void flow_default_kept_arg__elem() {
  p('fixture.dart:154:6 flow_default_kept_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__elem(a);
  final r2 = growflow_default_kept_arg__elem(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__call(int x, [int y = -5]) {
  p('fixture.dart:168:5 growctrl_1__call');
  return x + y;
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:173:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__call(a);
  final r2 = growctrl_1__call(-5, b);
  final r = r1 + r2;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:184:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

int growctrl_1__generic(int x, [int y = -5]) {
  p('fixture.dart:190:5 growctrl_1__generic');
  return x + y;
}

void ctrl_1__generic() {
  p('fixture.dart:195:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:201:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__generic(a);
  final r2 = growctrl_1__generic(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__file(int x, [int y = -5]) {
  p('fixture.dart:213:5 growctrl_1__file');
  return x + y;
}

void ctrl_1__file() {
  p('fixture.dart:218:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:224:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

int growctrl_1__closure(int x, [int y = -5]) {
  p('fixture.dart:230:5 growctrl_1__closure');
  return x + y;
}

void ctrl_1__closure() {
  p('fixture.dart:235:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:238:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__closure(a);
    final r2 = growctrl_1__closure(-5, b);
    final r = r1 + r2;
    sink(r);
  };
  ctxCl();
}

int growctrl_1__iface(int x, [int y = -5]) {
  p('fixture.dart:251:5 growctrl_1__iface');
  return x + y;
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:261:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__iface(a);
    final r2 = growctrl_1__iface(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:273:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

int growctrl_1__field(int x, [int y = -5]) {
  p('fixture.dart:280:5 growctrl_1__field');
  return x + y;
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:289:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__field(a);
  final r2 = growctrl_1__field(-5, b);
  final r = r1 + r2;
  sink(r);
}

int growctrl_1__elem(int x, [int y = -5]) {
  p('fixture.dart:304:5 growctrl_1__elem');
  return x + y;
}

void ctrl_1__elem() {
  p('fixture.dart:309:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__elem(a);
  final r2 = growctrl_1__elem(-5, b);
  final r = r1 + r2;
  sink(r);
}

String growflow_default_kept_arg_string__call(String x, [String y = "mark"]) {
  p('fixture.dart:323:8 growflow_default_kept_arg_string__call');
  return x + y;
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:328:6 ctxCallSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__call(a);
  final r2 = growflow_default_kept_arg_string__call("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

void flow_default_kept_arg_string__call() {
  p('fixture.dart:339:6 flow_default_kept_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

String growflow_default_kept_arg_string__generic(String x, [String y = "mark"]) {
  p('fixture.dart:345:8 growflow_default_kept_arg_string__generic');
  return x + y;
}

void flow_default_kept_arg_string__generic() {
  p('fixture.dart:350:6 flow_default_kept_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:356:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__generic(a);
  final r2 = growflow_default_kept_arg_string__generic("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growflow_default_kept_arg_string__file(String x, [String y = "mark"]) {
  p('fixture.dart:368:8 growflow_default_kept_arg_string__file');
  return x + y;
}

void flow_default_kept_arg_string__file() {
  p('fixture.dart:373:6 flow_default_kept_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_default_kept_arg_string__pkg() {
  p('fixture.dart:379:6 flow_default_kept_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

String growflow_default_kept_arg_string__closure(String x, [String y = "mark"]) {
  p('fixture.dart:385:8 growflow_default_kept_arg_string__closure');
  return x + y;
}

void flow_default_kept_arg_string__closure() {
  p('fixture.dart:390:6 flow_default_kept_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:393:17 func-lit');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r1 = growflow_default_kept_arg_string__closure(a);
    final r2 = growflow_default_kept_arg_string__closure("mark", b);
    final r = r1 + r2;
    sinkString(r);
  };
  ctxCl();
}

String growflow_default_kept_arg_string__iface(String x, [String y = "mark"]) {
  p('fixture.dart:406:8 growflow_default_kept_arg_string__iface');
  return x + y;
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:416:8 CtxImplSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r1 = growflow_default_kept_arg_string__iface(a);
    final r2 = growflow_default_kept_arg_string__iface("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

void flow_default_kept_arg_string__iface() {
  p('fixture.dart:428:6 flow_default_kept_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

String growflow_default_kept_arg_string__field(String x, [String y = "mark"]) {
  p('fixture.dart:435:8 growflow_default_kept_arg_string__field');
  return x + y;
}

class CtxBoxSE {
  String f = "";
}

void flow_default_kept_arg_string__field() {
  p('fixture.dart:444:6 flow_default_kept_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__field(a);
  final r2 = growflow_default_kept_arg_string__field("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growflow_default_kept_arg_string__elem(String x, [String y = "mark"]) {
  p('fixture.dart:459:8 growflow_default_kept_arg_string__elem');
  return x + y;
}

void flow_default_kept_arg_string__elem() {
  p('fixture.dart:464:6 flow_default_kept_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final r1 = growflow_default_kept_arg_string__elem(a);
  final r2 = growflow_default_kept_arg_string__elem("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growctrl_2__call(String x, [String y = "mark"]) {
  p('fixture.dart:478:8 growctrl_2__call');
  return x + y;
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:483:6 ctxCallSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__call(a);
  final r2 = growctrl_2__call("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:494:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

String growctrl_2__generic(String x, [String y = "mark"]) {
  p('fixture.dart:500:8 growctrl_2__generic');
  return x + y;
}

void ctrl_2__generic() {
  p('fixture.dart:505:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:511:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__generic(a);
  final r2 = growctrl_2__generic("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growctrl_2__file(String x, [String y = "mark"]) {
  p('fixture.dart:523:8 growctrl_2__file');
  return x + y;
}

void ctrl_2__file() {
  p('fixture.dart:528:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:534:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

String growctrl_2__closure(String x, [String y = "mark"]) {
  p('fixture.dart:540:8 growctrl_2__closure');
  return x + y;
}

void ctrl_2__closure() {
  p('fixture.dart:545:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:548:17 func-lit');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r1 = growctrl_2__closure(a);
    final r2 = growctrl_2__closure("mark", b);
    final r = r1 + r2;
    sinkString(r);
  };
  ctxCl();
}

String growctrl_2__iface(String x, [String y = "mark"]) {
  p('fixture.dart:561:8 growctrl_2__iface');
  return x + y;
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:571:8 CtxImplSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r1 = growctrl_2__iface(a);
    final r2 = growctrl_2__iface("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:583:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

String growctrl_2__field(String x, [String y = "mark"]) {
  p('fixture.dart:590:8 growctrl_2__field');
  return x + y;
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:599:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__field(a);
  final r2 = growctrl_2__field("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

String growctrl_2__elem(String x, [String y = "mark"]) {
  p('fixture.dart:614:8 growctrl_2__elem');
  return x + y;
}

void ctrl_2__elem() {
  p('fixture.dart:619:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final r1 = growctrl_2__elem(a);
  final r2 = growctrl_2__elem("mark", b);
  final r = r1 + r2;
  sinkString(r);
}

int growflow_default_kept_arg__mixin(int x, [int y = -5]) {
  p('fixture.dart:633:5 growflow_default_kept_arg__mixin');
  return x + y;
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:639:8 CtxMixinE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    final r1 = growflow_default_kept_arg__mixin(a);
    final r2 = growflow_default_kept_arg__mixin(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_default_kept_arg__mixin() {
  p('fixture.dart:653:6 flow_default_kept_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

int growctrl_1__mixin(int x, [int y = -5]) {
  p('fixture.dart:660:5 growctrl_1__mixin');
  return x + y;
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:666:8 CtxMixinC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    final r1 = growctrl_1__mixin(a);
    final r2 = growctrl_1__mixin(-5, b);
    final r = r1 + r2;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:680:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

String growflow_default_kept_arg_string__mixin(String x, [String y = "mark"]) {
  p('fixture.dart:687:8 growflow_default_kept_arg_string__mixin');
  return x + y;
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:693:8 CtxMixinSE.run');
    final a = ctxSrc;
    final b = "c20";
    final u = "c30";
    final r1 = growflow_default_kept_arg_string__mixin(a);
    final r2 = growflow_default_kept_arg_string__mixin("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_default_kept_arg_string__mixin() {
  p('fixture.dart:707:6 flow_default_kept_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

String growctrl_2__mixin(String x, [String y = "mark"]) {
  p('fixture.dart:714:8 growctrl_2__mixin');
  return x + y;
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:720:8 CtxMixinSC.run');
    final a = "c10";
    final b = "c20";
    final u = ctxSrc;
    final r1 = growctrl_2__mixin(a);
    final r2 = growctrl_2__mixin("mark", b);
    final r = r1 + r2;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:734:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_kept_arg__call': flow_default_kept_arg__call, 'flow_default_kept_arg__generic': flow_default_kept_arg__generic, 'flow_default_kept_arg__file': flow_default_kept_arg__file, 'flow_default_kept_arg__pkg': flow_default_kept_arg__pkg, 'flow_default_kept_arg__closure': flow_default_kept_arg__closure, 'flow_default_kept_arg__iface': flow_default_kept_arg__iface, 'flow_default_kept_arg__field': flow_default_kept_arg__field, 'flow_default_kept_arg__elem': flow_default_kept_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_default_kept_arg_string__call': flow_default_kept_arg_string__call, 'flow_default_kept_arg_string__generic': flow_default_kept_arg_string__generic, 'flow_default_kept_arg_string__file': flow_default_kept_arg_string__file, 'flow_default_kept_arg_string__pkg': flow_default_kept_arg_string__pkg, 'flow_default_kept_arg_string__closure': flow_default_kept_arg_string__closure, 'flow_default_kept_arg_string__iface': flow_default_kept_arg_string__iface, 'flow_default_kept_arg_string__field': flow_default_kept_arg_string__field, 'flow_default_kept_arg_string__elem': flow_default_kept_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_default_kept_arg__mixin': flow_default_kept_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_default_kept_arg_string__mixin': flow_default_kept_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
