import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg__call {
  int v = 0;
}

extension BxExtflow_extension_method_arg__call on Bxflow_extension_method_arg__call {
  int add(int by) {
    p('fixture.dart:18:7 BxExtflow_extension_method_arg__call.add');
    return v + by;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__call();
  final r = b.add(a);
  sink(r);
}

void flow_extension_method_arg__call() {
  p('fixture.dart:33:6 flow_extension_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bxflow_extension_method_arg__generic {
  int v = 0;
}

extension BxExtflow_extension_method_arg__generic on Bxflow_extension_method_arg__generic {
  int add(int by) {
    p('fixture.dart:44:7 BxExtflow_extension_method_arg__generic.add');
    return v + by;
  }
}

void flow_extension_method_arg__generic() {
  p('fixture.dart:50:6 flow_extension_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:56:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__generic();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg__file {
  int v = 0;
}

extension BxExtflow_extension_method_arg__file on Bxflow_extension_method_arg__file {
  int add(int by) {
    p('fixture.dart:71:7 BxExtflow_extension_method_arg__file.add');
    return v + by;
  }
}

void flow_extension_method_arg__file() {
  p('fixture.dart:77:6 flow_extension_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_method_arg__pkg() {
  p('fixture.dart:83:6 flow_extension_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bxflow_extension_method_arg__closure {
  int v = 0;
}

extension BxExtflow_extension_method_arg__closure on Bxflow_extension_method_arg__closure {
  int add(int by) {
    p('fixture.dart:94:7 BxExtflow_extension_method_arg__closure.add');
    return v + by;
  }
}

void flow_extension_method_arg__closure() {
  p('fixture.dart:100:6 flow_extension_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:103:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__closure();
    final r = b.add(a);
    sink(r);
  };
  ctxCl();
}

class Bxflow_extension_method_arg__iface {
  int v = 0;
}

extension BxExtflow_extension_method_arg__iface on Bxflow_extension_method_arg__iface {
  int add(int by) {
    p('fixture.dart:119:7 BxExtflow_extension_method_arg__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:130:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__iface();
    final r = b.add(a);
    sink(r);
  }
}

void flow_extension_method_arg__iface() {
  p('fixture.dart:140:6 flow_extension_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bxflow_extension_method_arg__field {
  int v = 0;
}

extension BxExtflow_extension_method_arg__field on Bxflow_extension_method_arg__field {
  int add(int by) {
    p('fixture.dart:152:7 BxExtflow_extension_method_arg__field.add');
    return v + by;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_method_arg__field() {
  p('fixture.dart:162:6 flow_extension_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__field();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg__elem {
  int v = 0;
}

extension BxExtflow_extension_method_arg__elem on Bxflow_extension_method_arg__elem {
  int add(int by) {
    p('fixture.dart:180:7 BxExtflow_extension_method_arg__elem.add');
    return v + by;
  }
}

void flow_extension_method_arg__elem() {
  p('fixture.dart:186:6 flow_extension_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__elem();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__call {
  int v = 0;
}

extension BxExtctrl_1__call on Bxctrl_1__call {
  int add(int by) {
    p('fixture.dart:203:7 BxExtctrl_1__call.add');
    return v + by;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:209:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__call();
  final r = b.add(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:218:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bxctrl_1__generic {
  int v = 0;
}

extension BxExtctrl_1__generic on Bxctrl_1__generic {
  int add(int by) {
    p('fixture.dart:229:7 BxExtctrl_1__generic.add');
    return v + by;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:235:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:241:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__generic();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__file {
  int v = 0;
}

extension BxExtctrl_1__file on Bxctrl_1__file {
  int add(int by) {
    p('fixture.dart:256:7 BxExtctrl_1__file.add');
    return v + by;
  }
}

void ctrl_1__file() {
  p('fixture.dart:262:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:268:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bxctrl_1__closure {
  int v = 0;
}

extension BxExtctrl_1__closure on Bxctrl_1__closure {
  int add(int by) {
    p('fixture.dart:279:7 BxExtctrl_1__closure.add');
    return v + by;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:285:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:288:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__closure();
    final r = b.add(a);
    sink(r);
  };
  ctxCl();
}

class Bxctrl_1__iface {
  int v = 0;
}

extension BxExtctrl_1__iface on Bxctrl_1__iface {
  int add(int by) {
    p('fixture.dart:304:7 BxExtctrl_1__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:315:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__iface();
    final r = b.add(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:325:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bxctrl_1__field {
  int v = 0;
}

extension BxExtctrl_1__field on Bxctrl_1__field {
  int add(int by) {
    p('fixture.dart:337:7 BxExtctrl_1__field.add');
    return v + by;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:347:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__field();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__elem {
  int v = 0;
}

extension BxExtctrl_1__elem on Bxctrl_1__elem {
  int add(int by) {
    p('fixture.dart:365:7 BxExtctrl_1__elem.add');
    return v + by;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:371:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__elem();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg_string__call {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__call on Bxflow_extension_method_arg_string__call {
  String add(String by) {
    p('fixture.dart:388:10 BxExtflow_extension_method_arg_string__call.add');
    return v + by;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:394:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__call();
  final r = b.add(a);
  sinkString(r);
}

void flow_extension_method_arg_string__call() {
  p('fixture.dart:403:6 flow_extension_method_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Bxflow_extension_method_arg_string__generic {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__generic on Bxflow_extension_method_arg_string__generic {
  String add(String by) {
    p('fixture.dart:414:10 BxExtflow_extension_method_arg_string__generic.add');
    return v + by;
  }
}

void flow_extension_method_arg_string__generic() {
  p('fixture.dart:420:6 flow_extension_method_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:426:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__generic();
  final r = b.add(a);
  sinkString(r);
}

class Bxflow_extension_method_arg_string__file {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__file on Bxflow_extension_method_arg_string__file {
  String add(String by) {
    p('fixture.dart:441:10 BxExtflow_extension_method_arg_string__file.add');
    return v + by;
  }
}

void flow_extension_method_arg_string__file() {
  p('fixture.dart:447:6 flow_extension_method_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_extension_method_arg_string__pkg() {
  p('fixture.dart:453:6 flow_extension_method_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Bxflow_extension_method_arg_string__closure {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__closure on Bxflow_extension_method_arg_string__closure {
  String add(String by) {
    p('fixture.dart:464:10 BxExtflow_extension_method_arg_string__closure.add');
    return v + by;
  }
}

void flow_extension_method_arg_string__closure() {
  p('fixture.dart:470:6 flow_extension_method_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:473:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_extension_method_arg_string__closure();
    final r = b.add(a);
    sinkString(r);
  };
  ctxCl();
}

class Bxflow_extension_method_arg_string__iface {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__iface on Bxflow_extension_method_arg_string__iface {
  String add(String by) {
    p('fixture.dart:489:10 BxExtflow_extension_method_arg_string__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:500:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_extension_method_arg_string__iface();
    final r = b.add(a);
    sinkString(r);
  }
}

void flow_extension_method_arg_string__iface() {
  p('fixture.dart:510:6 flow_extension_method_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Bxflow_extension_method_arg_string__field {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__field on Bxflow_extension_method_arg_string__field {
  String add(String by) {
    p('fixture.dart:522:10 BxExtflow_extension_method_arg_string__field.add');
    return v + by;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_extension_method_arg_string__field() {
  p('fixture.dart:532:6 flow_extension_method_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__field();
  final r = b.add(a);
  sinkString(r);
}

class Bxflow_extension_method_arg_string__elem {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__elem on Bxflow_extension_method_arg_string__elem {
  String add(String by) {
    p('fixture.dart:550:10 BxExtflow_extension_method_arg_string__elem.add');
    return v + by;
  }
}

void flow_extension_method_arg_string__elem() {
  p('fixture.dart:556:6 flow_extension_method_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__elem();
  final r = b.add(a);
  sinkString(r);
}

class Bxctrl_2__call {
  String v = "";
}

extension BxExtctrl_2__call on Bxctrl_2__call {
  String add(String by) {
    p('fixture.dart:573:10 BxExtctrl_2__call.add');
    return v + by;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:579:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__call();
  final r = b.add(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:588:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Bxctrl_2__generic {
  String v = "";
}

extension BxExtctrl_2__generic on Bxctrl_2__generic {
  String add(String by) {
    p('fixture.dart:599:10 BxExtctrl_2__generic.add');
    return v + by;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:605:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:611:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__generic();
  final r = b.add(a);
  sinkString(r);
}

class Bxctrl_2__file {
  String v = "";
}

extension BxExtctrl_2__file on Bxctrl_2__file {
  String add(String by) {
    p('fixture.dart:626:10 BxExtctrl_2__file.add');
    return v + by;
  }
}

void ctrl_2__file() {
  p('fixture.dart:632:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:638:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Bxctrl_2__closure {
  String v = "";
}

extension BxExtctrl_2__closure on Bxctrl_2__closure {
  String add(String by) {
    p('fixture.dart:649:10 BxExtctrl_2__closure.add');
    return v + by;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:655:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:658:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__closure();
    final r = b.add(a);
    sinkString(r);
  };
  ctxCl();
}

class Bxctrl_2__iface {
  String v = "";
}

extension BxExtctrl_2__iface on Bxctrl_2__iface {
  String add(String by) {
    p('fixture.dart:674:10 BxExtctrl_2__iface.add');
    return v + by;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:685:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__iface();
    final r = b.add(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:695:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Bxctrl_2__field {
  String v = "";
}

extension BxExtctrl_2__field on Bxctrl_2__field {
  String add(String by) {
    p('fixture.dart:707:10 BxExtctrl_2__field.add');
    return v + by;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:717:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__field();
  final r = b.add(a);
  sinkString(r);
}

class Bxctrl_2__elem {
  String v = "";
}

extension BxExtctrl_2__elem on Bxctrl_2__elem {
  String add(String by) {
    p('fixture.dart:735:10 BxExtctrl_2__elem.add');
    return v + by;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:741:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__elem();
  final r = b.add(a);
  sinkString(r);
}

class Bxflow_extension_method_arg__mixin {
  int v = 0;
}

extension BxExtflow_extension_method_arg__mixin on Bxflow_extension_method_arg__mixin {
  int add(int by) {
    p('fixture.dart:758:7 BxExtflow_extension_method_arg__mixin.add');
    return v + by;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:765:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Bxflow_extension_method_arg__mixin();
    final r = b.add(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_method_arg__mixin() {
  p('fixture.dart:777:6 flow_extension_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Bxctrl_1__mixin {
  int v = 0;
}

extension BxExtctrl_1__mixin on Bxctrl_1__mixin {
  int add(int by) {
    p('fixture.dart:789:7 BxExtctrl_1__mixin.add');
    return v + by;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:796:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Bxctrl_1__mixin();
    final r = b.add(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:808:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Bxflow_extension_method_arg_string__mixin {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__mixin on Bxflow_extension_method_arg_string__mixin {
  String add(String by) {
    p('fixture.dart:820:10 BxExtflow_extension_method_arg_string__mixin.add');
    return v + by;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:827:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Bxflow_extension_method_arg_string__mixin();
    final r = b.add(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_extension_method_arg_string__mixin() {
  p('fixture.dart:839:6 flow_extension_method_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Bxctrl_2__mixin {
  String v = "";
}

extension BxExtctrl_2__mixin on Bxctrl_2__mixin {
  String add(String by) {
    p('fixture.dart:851:10 BxExtctrl_2__mixin.add');
    return v + by;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:858:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Bxctrl_2__mixin();
    final r = b.add(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:870:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg__call': flow_extension_method_arg__call, 'flow_extension_method_arg__generic': flow_extension_method_arg__generic, 'flow_extension_method_arg__file': flow_extension_method_arg__file, 'flow_extension_method_arg__pkg': flow_extension_method_arg__pkg, 'flow_extension_method_arg__closure': flow_extension_method_arg__closure, 'flow_extension_method_arg__iface': flow_extension_method_arg__iface, 'flow_extension_method_arg__field': flow_extension_method_arg__field, 'flow_extension_method_arg__elem': flow_extension_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_method_arg_string__call': flow_extension_method_arg_string__call, 'flow_extension_method_arg_string__generic': flow_extension_method_arg_string__generic, 'flow_extension_method_arg_string__file': flow_extension_method_arg_string__file, 'flow_extension_method_arg_string__pkg': flow_extension_method_arg_string__pkg, 'flow_extension_method_arg_string__closure': flow_extension_method_arg_string__closure, 'flow_extension_method_arg_string__iface': flow_extension_method_arg_string__iface, 'flow_extension_method_arg_string__field': flow_extension_method_arg_string__field, 'flow_extension_method_arg_string__elem': flow_extension_method_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_extension_method_arg__mixin': flow_extension_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_extension_method_arg_string__mixin': flow_extension_method_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
