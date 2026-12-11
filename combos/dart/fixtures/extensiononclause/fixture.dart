import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bqflow_extension_on_sub_method_arg__call {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__call extends Bqflow_extension_on_sub_method_arg__call {}

extension SqExtflow_extension_on_sub_method_arg__call on Sqflow_extension_on_sub_method_arg__call {
  int addSub(int by) {
    p('fixture.dart:20:7 SqExtflow_extension_on_sub_method_arg__call.addSub');
    return v + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__call();
  final r = s.addSub(a);
  sink(r);
}

void flow_extension_on_sub_method_arg__call() {
  p('fixture.dart:35:6 flow_extension_on_sub_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bqflow_extension_on_sub_method_arg__generic {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__generic extends Bqflow_extension_on_sub_method_arg__generic {}

extension SqExtflow_extension_on_sub_method_arg__generic on Sqflow_extension_on_sub_method_arg__generic {
  int addSub(int by) {
    p('fixture.dart:48:7 SqExtflow_extension_on_sub_method_arg__generic.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__generic() {
  p('fixture.dart:54:6 flow_extension_on_sub_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:60:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__generic();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg__file {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__file extends Bqflow_extension_on_sub_method_arg__file {}

extension SqExtflow_extension_on_sub_method_arg__file on Sqflow_extension_on_sub_method_arg__file {
  int addSub(int by) {
    p('fixture.dart:77:7 SqExtflow_extension_on_sub_method_arg__file.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__file() {
  p('fixture.dart:83:6 flow_extension_on_sub_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_on_sub_method_arg__pkg() {
  p('fixture.dart:89:6 flow_extension_on_sub_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bqflow_extension_on_sub_method_arg__closure {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__closure extends Bqflow_extension_on_sub_method_arg__closure {}

extension SqExtflow_extension_on_sub_method_arg__closure on Sqflow_extension_on_sub_method_arg__closure {
  int addSub(int by) {
    p('fixture.dart:102:7 SqExtflow_extension_on_sub_method_arg__closure.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__closure() {
  p('fixture.dart:108:6 flow_extension_on_sub_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:111:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__closure();
    final r = s.addSub(a);
    sink(r);
  };
  ctxCl();
}

class Bqflow_extension_on_sub_method_arg__iface {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__iface extends Bqflow_extension_on_sub_method_arg__iface {}

extension SqExtflow_extension_on_sub_method_arg__iface on Sqflow_extension_on_sub_method_arg__iface {
  int addSub(int by) {
    p('fixture.dart:129:7 SqExtflow_extension_on_sub_method_arg__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:140:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__iface();
    final r = s.addSub(a);
    sink(r);
  }
}

void flow_extension_on_sub_method_arg__iface() {
  p('fixture.dart:150:6 flow_extension_on_sub_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bqflow_extension_on_sub_method_arg__field {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__field extends Bqflow_extension_on_sub_method_arg__field {}

extension SqExtflow_extension_on_sub_method_arg__field on Sqflow_extension_on_sub_method_arg__field {
  int addSub(int by) {
    p('fixture.dart:164:7 SqExtflow_extension_on_sub_method_arg__field.addSub');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_on_sub_method_arg__field() {
  p('fixture.dart:174:6 flow_extension_on_sub_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__field();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg__elem {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__elem extends Bqflow_extension_on_sub_method_arg__elem {}

extension SqExtflow_extension_on_sub_method_arg__elem on Sqflow_extension_on_sub_method_arg__elem {
  int addSub(int by) {
    p('fixture.dart:194:7 SqExtflow_extension_on_sub_method_arg__elem.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg__elem() {
  p('fixture.dart:200:6 flow_extension_on_sub_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__elem();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__call {
  int v = 0;
}

class Sqctrl_1__call extends Bqctrl_1__call {}

extension SqExtctrl_1__call on Sqctrl_1__call {
  int addSub(int by) {
    p('fixture.dart:219:7 SqExtctrl_1__call.addSub');
    return v + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:225:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__call();
  final r = s.addSub(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:234:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bqctrl_1__generic {
  int v = 0;
}

class Sqctrl_1__generic extends Bqctrl_1__generic {}

extension SqExtctrl_1__generic on Sqctrl_1__generic {
  int addSub(int by) {
    p('fixture.dart:247:7 SqExtctrl_1__generic.addSub');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:253:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:259:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__generic();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__file {
  int v = 0;
}

class Sqctrl_1__file extends Bqctrl_1__file {}

extension SqExtctrl_1__file on Sqctrl_1__file {
  int addSub(int by) {
    p('fixture.dart:276:7 SqExtctrl_1__file.addSub');
    return v + by;
  }
}

void ctrl_1__file() {
  p('fixture.dart:282:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:288:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bqctrl_1__closure {
  int v = 0;
}

class Sqctrl_1__closure extends Bqctrl_1__closure {}

extension SqExtctrl_1__closure on Sqctrl_1__closure {
  int addSub(int by) {
    p('fixture.dart:301:7 SqExtctrl_1__closure.addSub');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:307:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:310:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__closure();
    final r = s.addSub(a);
    sink(r);
  };
  ctxCl();
}

class Bqctrl_1__iface {
  int v = 0;
}

class Sqctrl_1__iface extends Bqctrl_1__iface {}

extension SqExtctrl_1__iface on Sqctrl_1__iface {
  int addSub(int by) {
    p('fixture.dart:328:7 SqExtctrl_1__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:339:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__iface();
    final r = s.addSub(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:349:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bqctrl_1__field {
  int v = 0;
}

class Sqctrl_1__field extends Bqctrl_1__field {}

extension SqExtctrl_1__field on Sqctrl_1__field {
  int addSub(int by) {
    p('fixture.dart:363:7 SqExtctrl_1__field.addSub');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:373:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__field();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__elem {
  int v = 0;
}

class Sqctrl_1__elem extends Bqctrl_1__elem {}

extension SqExtctrl_1__elem on Sqctrl_1__elem {
  int addSub(int by) {
    p('fixture.dart:393:7 SqExtctrl_1__elem.addSub');
    return v + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:399:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__elem();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg_string__call {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__call extends Bqflow_extension_on_sub_method_arg_string__call {}

extension SqExtflow_extension_on_sub_method_arg_string__call on Sqflow_extension_on_sub_method_arg_string__call {
  String addSub(String by) {
    p('fixture.dart:418:10 SqExtflow_extension_on_sub_method_arg_string__call.addSub');
    return v + by;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:424:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__call();
  final r = s.addSub(a);
  sinkString(r);
}

void flow_extension_on_sub_method_arg_string__call() {
  p('fixture.dart:433:6 flow_extension_on_sub_method_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__generic {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__generic extends Bqflow_extension_on_sub_method_arg_string__generic {}

extension SqExtflow_extension_on_sub_method_arg_string__generic on Sqflow_extension_on_sub_method_arg_string__generic {
  String addSub(String by) {
    p('fixture.dart:446:10 SqExtflow_extension_on_sub_method_arg_string__generic.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg_string__generic() {
  p('fixture.dart:452:6 flow_extension_on_sub_method_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:458:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__generic();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqflow_extension_on_sub_method_arg_string__file {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__file extends Bqflow_extension_on_sub_method_arg_string__file {}

extension SqExtflow_extension_on_sub_method_arg_string__file on Sqflow_extension_on_sub_method_arg_string__file {
  String addSub(String by) {
    p('fixture.dart:475:10 SqExtflow_extension_on_sub_method_arg_string__file.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg_string__file() {
  p('fixture.dart:481:6 flow_extension_on_sub_method_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_extension_on_sub_method_arg_string__pkg() {
  p('fixture.dart:487:6 flow_extension_on_sub_method_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__closure {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__closure extends Bqflow_extension_on_sub_method_arg_string__closure {}

extension SqExtflow_extension_on_sub_method_arg_string__closure on Sqflow_extension_on_sub_method_arg_string__closure {
  String addSub(String by) {
    p('fixture.dart:500:10 SqExtflow_extension_on_sub_method_arg_string__closure.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg_string__closure() {
  p('fixture.dart:506:6 flow_extension_on_sub_method_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:509:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final s = Sqflow_extension_on_sub_method_arg_string__closure();
    final r = s.addSub(a);
    sinkString(r);
  };
  ctxCl();
}

class Bqflow_extension_on_sub_method_arg_string__iface {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__iface extends Bqflow_extension_on_sub_method_arg_string__iface {}

extension SqExtflow_extension_on_sub_method_arg_string__iface on Sqflow_extension_on_sub_method_arg_string__iface {
  String addSub(String by) {
    p('fixture.dart:527:10 SqExtflow_extension_on_sub_method_arg_string__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:538:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final s = Sqflow_extension_on_sub_method_arg_string__iface();
    final r = s.addSub(a);
    sinkString(r);
  }
}

void flow_extension_on_sub_method_arg_string__iface() {
  p('fixture.dart:548:6 flow_extension_on_sub_method_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__field {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__field extends Bqflow_extension_on_sub_method_arg_string__field {}

extension SqExtflow_extension_on_sub_method_arg_string__field on Sqflow_extension_on_sub_method_arg_string__field {
  String addSub(String by) {
    p('fixture.dart:562:10 SqExtflow_extension_on_sub_method_arg_string__field.addSub');
    return v + by;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_extension_on_sub_method_arg_string__field() {
  p('fixture.dart:572:6 flow_extension_on_sub_method_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__field();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqflow_extension_on_sub_method_arg_string__elem {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__elem extends Bqflow_extension_on_sub_method_arg_string__elem {}

extension SqExtflow_extension_on_sub_method_arg_string__elem on Sqflow_extension_on_sub_method_arg_string__elem {
  String addSub(String by) {
    p('fixture.dart:592:10 SqExtflow_extension_on_sub_method_arg_string__elem.addSub');
    return v + by;
  }
}

void flow_extension_on_sub_method_arg_string__elem() {
  p('fixture.dart:598:6 flow_extension_on_sub_method_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__elem();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqctrl_2__call {
  String v = "";
}

class Sqctrl_2__call extends Bqctrl_2__call {}

extension SqExtctrl_2__call on Sqctrl_2__call {
  String addSub(String by) {
    p('fixture.dart:617:10 SqExtctrl_2__call.addSub');
    return v + by;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:623:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__call();
  final r = s.addSub(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:632:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Bqctrl_2__generic {
  String v = "";
}

class Sqctrl_2__generic extends Bqctrl_2__generic {}

extension SqExtctrl_2__generic on Sqctrl_2__generic {
  String addSub(String by) {
    p('fixture.dart:645:10 SqExtctrl_2__generic.addSub');
    return v + by;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:651:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:657:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__generic();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqctrl_2__file {
  String v = "";
}

class Sqctrl_2__file extends Bqctrl_2__file {}

extension SqExtctrl_2__file on Sqctrl_2__file {
  String addSub(String by) {
    p('fixture.dart:674:10 SqExtctrl_2__file.addSub');
    return v + by;
  }
}

void ctrl_2__file() {
  p('fixture.dart:680:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:686:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Bqctrl_2__closure {
  String v = "";
}

class Sqctrl_2__closure extends Bqctrl_2__closure {}

extension SqExtctrl_2__closure on Sqctrl_2__closure {
  String addSub(String by) {
    p('fixture.dart:699:10 SqExtctrl_2__closure.addSub');
    return v + by;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:705:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:708:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final s = Sqctrl_2__closure();
    final r = s.addSub(a);
    sinkString(r);
  };
  ctxCl();
}

class Bqctrl_2__iface {
  String v = "";
}

class Sqctrl_2__iface extends Bqctrl_2__iface {}

extension SqExtctrl_2__iface on Sqctrl_2__iface {
  String addSub(String by) {
    p('fixture.dart:726:10 SqExtctrl_2__iface.addSub');
    return v + by;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:737:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final s = Sqctrl_2__iface();
    final r = s.addSub(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:747:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Bqctrl_2__field {
  String v = "";
}

class Sqctrl_2__field extends Bqctrl_2__field {}

extension SqExtctrl_2__field on Sqctrl_2__field {
  String addSub(String by) {
    p('fixture.dart:761:10 SqExtctrl_2__field.addSub');
    return v + by;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:771:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__field();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqctrl_2__elem {
  String v = "";
}

class Sqctrl_2__elem extends Bqctrl_2__elem {}

extension SqExtctrl_2__elem on Sqctrl_2__elem {
  String addSub(String by) {
    p('fixture.dart:791:10 SqExtctrl_2__elem.addSub');
    return v + by;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:797:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__elem();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqflow_extension_on_sub_method_arg__mixin {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__mixin extends Bqflow_extension_on_sub_method_arg__mixin {}

extension SqExtflow_extension_on_sub_method_arg__mixin on Sqflow_extension_on_sub_method_arg__mixin {
  int addSub(int by) {
    p('fixture.dart:816:7 SqExtflow_extension_on_sub_method_arg__mixin.addSub');
    return v + by;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:823:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final s = Sqflow_extension_on_sub_method_arg__mixin();
    final r = s.addSub(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_on_sub_method_arg__mixin() {
  p('fixture.dart:835:6 flow_extension_on_sub_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Bqctrl_1__mixin {
  int v = 0;
}

class Sqctrl_1__mixin extends Bqctrl_1__mixin {}

extension SqExtctrl_1__mixin on Sqctrl_1__mixin {
  int addSub(int by) {
    p('fixture.dart:849:7 SqExtctrl_1__mixin.addSub');
    return v + by;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:856:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final s = Sqctrl_1__mixin();
    final r = s.addSub(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:868:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Bqflow_extension_on_sub_method_arg_string__mixin {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__mixin extends Bqflow_extension_on_sub_method_arg_string__mixin {}

extension SqExtflow_extension_on_sub_method_arg_string__mixin on Sqflow_extension_on_sub_method_arg_string__mixin {
  String addSub(String by) {
    p('fixture.dart:882:10 SqExtflow_extension_on_sub_method_arg_string__mixin.addSub');
    return v + by;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:889:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final s = Sqflow_extension_on_sub_method_arg_string__mixin();
    final r = s.addSub(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_extension_on_sub_method_arg_string__mixin() {
  p('fixture.dart:901:6 flow_extension_on_sub_method_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Bqctrl_2__mixin {
  String v = "";
}

class Sqctrl_2__mixin extends Bqctrl_2__mixin {}

extension SqExtctrl_2__mixin on Sqctrl_2__mixin {
  String addSub(String by) {
    p('fixture.dart:915:10 SqExtctrl_2__mixin.addSub');
    return v + by;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:922:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final s = Sqctrl_2__mixin();
    final r = s.addSub(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:934:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_on_sub_method_arg__call': flow_extension_on_sub_method_arg__call, 'flow_extension_on_sub_method_arg__generic': flow_extension_on_sub_method_arg__generic, 'flow_extension_on_sub_method_arg__file': flow_extension_on_sub_method_arg__file, 'flow_extension_on_sub_method_arg__pkg': flow_extension_on_sub_method_arg__pkg, 'flow_extension_on_sub_method_arg__closure': flow_extension_on_sub_method_arg__closure, 'flow_extension_on_sub_method_arg__iface': flow_extension_on_sub_method_arg__iface, 'flow_extension_on_sub_method_arg__field': flow_extension_on_sub_method_arg__field, 'flow_extension_on_sub_method_arg__elem': flow_extension_on_sub_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_on_sub_method_arg_string__call': flow_extension_on_sub_method_arg_string__call, 'flow_extension_on_sub_method_arg_string__generic': flow_extension_on_sub_method_arg_string__generic, 'flow_extension_on_sub_method_arg_string__file': flow_extension_on_sub_method_arg_string__file, 'flow_extension_on_sub_method_arg_string__pkg': flow_extension_on_sub_method_arg_string__pkg, 'flow_extension_on_sub_method_arg_string__closure': flow_extension_on_sub_method_arg_string__closure, 'flow_extension_on_sub_method_arg_string__iface': flow_extension_on_sub_method_arg_string__iface, 'flow_extension_on_sub_method_arg_string__field': flow_extension_on_sub_method_arg_string__field, 'flow_extension_on_sub_method_arg_string__elem': flow_extension_on_sub_method_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_extension_on_sub_method_arg__mixin': flow_extension_on_sub_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_extension_on_sub_method_arg_string__mixin': flow_extension_on_sub_method_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
