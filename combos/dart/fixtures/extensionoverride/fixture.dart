import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__call {
  int v = 0;
}

extension EoExtflow_extension_override_getter__call on Eoflow_extension_override_getter__call {
  int get peek {
    p('fixture.dart:18:11 EoExtflow_extension_override_getter__call.peek');
    return v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__call();
  b.v = a;
  final r = EoExtflow_extension_override_getter__call(b).peek;
  sink(r);
}

void flow_extension_override_getter__call() {
  p('fixture.dart:34:6 flow_extension_override_getter__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Eoflow_extension_override_getter__generic {
  int v = 0;
}

extension EoExtflow_extension_override_getter__generic on Eoflow_extension_override_getter__generic {
  int get peek {
    p('fixture.dart:45:11 EoExtflow_extension_override_getter__generic.peek');
    return v;
  }
}

void flow_extension_override_getter__generic() {
  p('fixture.dart:51:6 flow_extension_override_getter__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:57:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__generic();
  b.v = a;
  final r = EoExtflow_extension_override_getter__generic(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter__file {
  int v = 0;
}

extension EoExtflow_extension_override_getter__file on Eoflow_extension_override_getter__file {
  int get peek {
    p('fixture.dart:73:11 EoExtflow_extension_override_getter__file.peek');
    return v;
  }
}

void flow_extension_override_getter__file() {
  p('fixture.dart:79:6 flow_extension_override_getter__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_override_getter__pkg() {
  p('fixture.dart:85:6 flow_extension_override_getter__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Eoflow_extension_override_getter__closure {
  int v = 0;
}

extension EoExtflow_extension_override_getter__closure on Eoflow_extension_override_getter__closure {
  int get peek {
    p('fixture.dart:96:11 EoExtflow_extension_override_getter__closure.peek');
    return v;
  }
}

void flow_extension_override_getter__closure() {
  p('fixture.dart:102:6 flow_extension_override_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__closure();
    b.v = a;
    final r = EoExtflow_extension_override_getter__closure(b).peek;
    sink(r);
  };
  ctxCl();
}

class Eoflow_extension_override_getter__iface {
  int v = 0;
}

extension EoExtflow_extension_override_getter__iface on Eoflow_extension_override_getter__iface {
  int get peek {
    p('fixture.dart:122:11 EoExtflow_extension_override_getter__iface.peek');
    return v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:133:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__iface();
    b.v = a;
    final r = EoExtflow_extension_override_getter__iface(b).peek;
    sink(r);
  }
}

void flow_extension_override_getter__iface() {
  p('fixture.dart:144:6 flow_extension_override_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Eoflow_extension_override_getter__field {
  int v = 0;
}

extension EoExtflow_extension_override_getter__field on Eoflow_extension_override_getter__field {
  int get peek {
    p('fixture.dart:156:11 EoExtflow_extension_override_getter__field.peek');
    return v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_override_getter__field() {
  p('fixture.dart:166:6 flow_extension_override_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__field();
  b.v = a;
  final r = EoExtflow_extension_override_getter__field(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter__elem {
  int v = 0;
}

extension EoExtflow_extension_override_getter__elem on Eoflow_extension_override_getter__elem {
  int get peek {
    p('fixture.dart:185:11 EoExtflow_extension_override_getter__elem.peek');
    return v;
  }
}

void flow_extension_override_getter__elem() {
  p('fixture.dart:191:6 flow_extension_override_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__elem();
  b.v = a;
  final r = EoExtflow_extension_override_getter__elem(b).peek;
  sink(r);
}

class Eoctrl_1__call {
  int v = 0;
}

extension EoExtctrl_1__call on Eoctrl_1__call {
  int get peek {
    p('fixture.dart:209:11 EoExtctrl_1__call.peek');
    return v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:215:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__call();
  b.v = a;
  final r = EoExtctrl_1__call(b).peek;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:225:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Eoctrl_1__generic {
  int v = 0;
}

extension EoExtctrl_1__generic on Eoctrl_1__generic {
  int get peek {
    p('fixture.dart:236:11 EoExtctrl_1__generic.peek');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:242:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:248:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__generic();
  b.v = a;
  final r = EoExtctrl_1__generic(b).peek;
  sink(r);
}

class Eoctrl_1__file {
  int v = 0;
}

extension EoExtctrl_1__file on Eoctrl_1__file {
  int get peek {
    p('fixture.dart:264:11 EoExtctrl_1__file.peek');
    return v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:270:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:276:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Eoctrl_1__closure {
  int v = 0;
}

extension EoExtctrl_1__closure on Eoctrl_1__closure {
  int get peek {
    p('fixture.dart:287:11 EoExtctrl_1__closure.peek');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:293:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:296:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__closure();
    b.v = a;
    final r = EoExtctrl_1__closure(b).peek;
    sink(r);
  };
  ctxCl();
}

class Eoctrl_1__iface {
  int v = 0;
}

extension EoExtctrl_1__iface on Eoctrl_1__iface {
  int get peek {
    p('fixture.dart:313:11 EoExtctrl_1__iface.peek');
    return v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:324:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__iface();
    b.v = a;
    final r = EoExtctrl_1__iface(b).peek;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:335:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Eoctrl_1__field {
  int v = 0;
}

extension EoExtctrl_1__field on Eoctrl_1__field {
  int get peek {
    p('fixture.dart:347:11 EoExtctrl_1__field.peek');
    return v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:357:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__field();
  b.v = a;
  final r = EoExtctrl_1__field(b).peek;
  sink(r);
}

class Eoctrl_1__elem {
  int v = 0;
}

extension EoExtctrl_1__elem on Eoctrl_1__elem {
  int get peek {
    p('fixture.dart:376:11 EoExtctrl_1__elem.peek');
    return v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:382:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__elem();
  b.v = a;
  final r = EoExtctrl_1__elem(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter_string__call {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__call on Eoflow_extension_override_getter_string__call {
  String get peek {
    p('fixture.dart:400:14 EoExtflow_extension_override_getter_string__call.peek');
    return v;
  }
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:406:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__call();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__call(b).peek;
  sinkString(r);
}

void flow_extension_override_getter_string__call() {
  p('fixture.dart:416:6 flow_extension_override_getter_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Eoflow_extension_override_getter_string__generic {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__generic on Eoflow_extension_override_getter_string__generic {
  String get peek {
    p('fixture.dart:427:14 EoExtflow_extension_override_getter_string__generic.peek');
    return v;
  }
}

void flow_extension_override_getter_string__generic() {
  p('fixture.dart:433:6 flow_extension_override_getter_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:439:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__generic();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__generic(b).peek;
  sinkString(r);
}

class Eoflow_extension_override_getter_string__file {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__file on Eoflow_extension_override_getter_string__file {
  String get peek {
    p('fixture.dart:455:14 EoExtflow_extension_override_getter_string__file.peek');
    return v;
  }
}

void flow_extension_override_getter_string__file() {
  p('fixture.dart:461:6 flow_extension_override_getter_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_extension_override_getter_string__pkg() {
  p('fixture.dart:467:6 flow_extension_override_getter_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Eoflow_extension_override_getter_string__closure {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__closure on Eoflow_extension_override_getter_string__closure {
  String get peek {
    p('fixture.dart:478:14 EoExtflow_extension_override_getter_string__closure.peek');
    return v;
  }
}

void flow_extension_override_getter_string__closure() {
  p('fixture.dart:484:6 flow_extension_override_getter_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:487:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final b = Eoflow_extension_override_getter_string__closure();
    b.v = a;
    final r = EoExtflow_extension_override_getter_string__closure(b).peek;
    sinkString(r);
  };
  ctxCl();
}

class Eoflow_extension_override_getter_string__iface {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__iface on Eoflow_extension_override_getter_string__iface {
  String get peek {
    p('fixture.dart:504:14 EoExtflow_extension_override_getter_string__iface.peek');
    return v;
  }
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:515:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Eoflow_extension_override_getter_string__iface();
    b.v = a;
    final r = EoExtflow_extension_override_getter_string__iface(b).peek;
    sinkString(r);
  }
}

void flow_extension_override_getter_string__iface() {
  p('fixture.dart:526:6 flow_extension_override_getter_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Eoflow_extension_override_getter_string__field {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__field on Eoflow_extension_override_getter_string__field {
  String get peek {
    p('fixture.dart:538:14 EoExtflow_extension_override_getter_string__field.peek');
    return v;
  }
}

class CtxBoxSE {
  String f = "";
}

void flow_extension_override_getter_string__field() {
  p('fixture.dart:548:6 flow_extension_override_getter_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__field();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__field(b).peek;
  sinkString(r);
}

class Eoflow_extension_override_getter_string__elem {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__elem on Eoflow_extension_override_getter_string__elem {
  String get peek {
    p('fixture.dart:567:14 EoExtflow_extension_override_getter_string__elem.peek');
    return v;
  }
}

void flow_extension_override_getter_string__elem() {
  p('fixture.dart:573:6 flow_extension_override_getter_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final b = Eoflow_extension_override_getter_string__elem();
  b.v = a;
  final r = EoExtflow_extension_override_getter_string__elem(b).peek;
  sinkString(r);
}

class Eoctrl_2__call {
  String v = "";
}

extension EoExtctrl_2__call on Eoctrl_2__call {
  String get peek {
    p('fixture.dart:591:14 EoExtctrl_2__call.peek');
    return v;
  }
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:597:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__call();
  b.v = a;
  final r = EoExtctrl_2__call(b).peek;
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:607:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Eoctrl_2__generic {
  String v = "";
}

extension EoExtctrl_2__generic on Eoctrl_2__generic {
  String get peek {
    p('fixture.dart:618:14 EoExtctrl_2__generic.peek');
    return v;
  }
}

void ctrl_2__generic() {
  p('fixture.dart:624:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:630:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__generic();
  b.v = a;
  final r = EoExtctrl_2__generic(b).peek;
  sinkString(r);
}

class Eoctrl_2__file {
  String v = "";
}

extension EoExtctrl_2__file on Eoctrl_2__file {
  String get peek {
    p('fixture.dart:646:14 EoExtctrl_2__file.peek');
    return v;
  }
}

void ctrl_2__file() {
  p('fixture.dart:652:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:658:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Eoctrl_2__closure {
  String v = "";
}

extension EoExtctrl_2__closure on Eoctrl_2__closure {
  String get peek {
    p('fixture.dart:669:14 EoExtctrl_2__closure.peek');
    return v;
  }
}

void ctrl_2__closure() {
  p('fixture.dart:675:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:678:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final b = Eoctrl_2__closure();
    b.v = a;
    final r = EoExtctrl_2__closure(b).peek;
    sinkString(r);
  };
  ctxCl();
}

class Eoctrl_2__iface {
  String v = "";
}

extension EoExtctrl_2__iface on Eoctrl_2__iface {
  String get peek {
    p('fixture.dart:695:14 EoExtctrl_2__iface.peek');
    return v;
  }
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:706:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Eoctrl_2__iface();
    b.v = a;
    final r = EoExtctrl_2__iface(b).peek;
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:717:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Eoctrl_2__field {
  String v = "";
}

extension EoExtctrl_2__field on Eoctrl_2__field {
  String get peek {
    p('fixture.dart:729:14 EoExtctrl_2__field.peek');
    return v;
  }
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:739:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__field();
  b.v = a;
  final r = EoExtctrl_2__field(b).peek;
  sinkString(r);
}

class Eoctrl_2__elem {
  String v = "";
}

extension EoExtctrl_2__elem on Eoctrl_2__elem {
  String get peek {
    p('fixture.dart:758:14 EoExtctrl_2__elem.peek');
    return v;
  }
}

void ctrl_2__elem() {
  p('fixture.dart:764:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final b = Eoctrl_2__elem();
  b.v = a;
  final r = EoExtctrl_2__elem(b).peek;
  sinkString(r);
}

class Eoflow_extension_override_getter__mixin {
  int v = 0;
}

extension EoExtflow_extension_override_getter__mixin on Eoflow_extension_override_getter__mixin {
  int get peek {
    p('fixture.dart:782:11 EoExtflow_extension_override_getter__mixin.peek');
    return v;
  }
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:789:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__mixin();
    b.v = a;
    final r = EoExtflow_extension_override_getter__mixin(b).peek;
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_extension_override_getter__mixin() {
  p('fixture.dart:802:6 flow_extension_override_getter__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Eoctrl_1__mixin {
  int v = 0;
}

extension EoExtctrl_1__mixin on Eoctrl_1__mixin {
  int get peek {
    p('fixture.dart:814:11 EoExtctrl_1__mixin.peek');
    return v;
  }
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:821:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__mixin();
    b.v = a;
    final r = EoExtctrl_1__mixin(b).peek;
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:834:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Eoflow_extension_override_getter_string__mixin {
  String v = "";
}

extension EoExtflow_extension_override_getter_string__mixin on Eoflow_extension_override_getter_string__mixin {
  String get peek {
    p('fixture.dart:846:14 EoExtflow_extension_override_getter_string__mixin.peek');
    return v;
  }
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:853:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final b = Eoflow_extension_override_getter_string__mixin();
    b.v = a;
    final r = EoExtflow_extension_override_getter_string__mixin(b).peek;
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_extension_override_getter_string__mixin() {
  p('fixture.dart:866:6 flow_extension_override_getter_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Eoctrl_2__mixin {
  String v = "";
}

extension EoExtctrl_2__mixin on Eoctrl_2__mixin {
  String get peek {
    p('fixture.dart:878:14 EoExtctrl_2__mixin.peek');
    return v;
  }
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:885:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final b = Eoctrl_2__mixin();
    b.v = a;
    final r = EoExtctrl_2__mixin(b).peek;
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:898:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__call': flow_extension_override_getter__call, 'flow_extension_override_getter__generic': flow_extension_override_getter__generic, 'flow_extension_override_getter__file': flow_extension_override_getter__file, 'flow_extension_override_getter__pkg': flow_extension_override_getter__pkg, 'flow_extension_override_getter__closure': flow_extension_override_getter__closure, 'flow_extension_override_getter__iface': flow_extension_override_getter__iface, 'flow_extension_override_getter__field': flow_extension_override_getter__field, 'flow_extension_override_getter__elem': flow_extension_override_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_extension_override_getter_string__call': flow_extension_override_getter_string__call, 'flow_extension_override_getter_string__generic': flow_extension_override_getter_string__generic, 'flow_extension_override_getter_string__file': flow_extension_override_getter_string__file, 'flow_extension_override_getter_string__pkg': flow_extension_override_getter_string__pkg, 'flow_extension_override_getter_string__closure': flow_extension_override_getter_string__closure, 'flow_extension_override_getter_string__iface': flow_extension_override_getter_string__iface, 'flow_extension_override_getter_string__field': flow_extension_override_getter_string__field, 'flow_extension_override_getter_string__elem': flow_extension_override_getter_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_extension_override_getter__mixin': flow_extension_override_getter__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_extension_override_getter_string__mixin': flow_extension_override_getter_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
