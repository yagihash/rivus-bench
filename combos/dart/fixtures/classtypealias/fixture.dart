import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bsflow_alias_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Bsflow_alias_mixin_super_arg__call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__call on Bsflow_alias_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:20:7 Mxflow_alias_mixin_super_arg__call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__call = Bsflow_alias_mixin_super_arg__call with Mxflow_alias_mixin_super_arg__call;

void ctxCallE(int ctxSrc) {
  p('fixture.dart:27:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_alias_mixin_super_arg__call() {
  p('fixture.dart:36:6 flow_alias_mixin_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:43:7 Bsflow_alias_mixin_super_arg__generic.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__generic on Bsflow_alias_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:49:7 Mxflow_alias_mixin_super_arg__generic.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__generic = Bsflow_alias_mixin_super_arg__generic with Mxflow_alias_mixin_super_arg__generic;

void flow_alias_mixin_super_arg__generic() {
  p('fixture.dart:56:6 flow_alias_mixin_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:62:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg__file {
  int pass(int v) {
    p('fixture.dart:73:7 Bsflow_alias_mixin_super_arg__file.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__file on Bsflow_alias_mixin_super_arg__file {
  int pass(int v) {
    p('fixture.dart:79:7 Mxflow_alias_mixin_super_arg__file.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__file = Bsflow_alias_mixin_super_arg__file with Mxflow_alias_mixin_super_arg__file;

void flow_alias_mixin_super_arg__file() {
  p('fixture.dart:86:6 flow_alias_mixin_super_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_alias_mixin_super_arg__pkg() {
  p('fixture.dart:92:6 flow_alias_mixin_super_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:99:7 Bsflow_alias_mixin_super_arg__closure.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__closure on Bsflow_alias_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:105:7 Mxflow_alias_mixin_super_arg__closure.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__closure = Bsflow_alias_mixin_super_arg__closure with Mxflow_alias_mixin_super_arg__closure;

void flow_alias_mixin_super_arg__closure() {
  p('fixture.dart:112:6 flow_alias_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:115:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:127:7 Bsflow_alias_mixin_super_arg__iface.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__iface on Bsflow_alias_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:133:7 Mxflow_alias_mixin_super_arg__iface.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__iface = Bsflow_alias_mixin_super_arg__iface with Mxflow_alias_mixin_super_arg__iface;

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:145:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_alias_mixin_super_arg__iface() {
  p('fixture.dart:155:6 flow_alias_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:163:7 Bsflow_alias_mixin_super_arg__field.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__field on Bsflow_alias_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:169:7 Mxflow_alias_mixin_super_arg__field.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__field = Bsflow_alias_mixin_super_arg__field with Mxflow_alias_mixin_super_arg__field;

class CtxBoxE {
  int f = 0;
}

void flow_alias_mixin_super_arg__field() {
  p('fixture.dart:180:6 flow_alias_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:194:7 Bsflow_alias_mixin_super_arg__elem.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__elem on Bsflow_alias_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:200:7 Mxflow_alias_mixin_super_arg__elem.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__elem = Bsflow_alias_mixin_super_arg__elem with Mxflow_alias_mixin_super_arg__elem;

void flow_alias_mixin_super_arg__elem() {
  p('fixture.dart:207:6 flow_alias_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:220:7 Bsctrl_1__call.pass');
    return v;
  }
}
mixin Mxctrl_1__call on Bsctrl_1__call {
  int pass(int v) {
    p('fixture.dart:226:7 Mxctrl_1__call.pass');
    return super.pass(v);
  }
}
class ABctrl_1__call = Bsctrl_1__call with Mxctrl_1__call;

void ctxCallC(int ctxSrc) {
  p('fixture.dart:233:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:242:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:249:7 Bsctrl_1__generic.pass');
    return v;
  }
}
mixin Mxctrl_1__generic on Bsctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:255:7 Mxctrl_1__generic.pass');
    return super.pass(v);
  }
}
class ABctrl_1__generic = Bsctrl_1__generic with Mxctrl_1__generic;

void ctrl_1__generic() {
  p('fixture.dart:262:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:268:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:279:7 Bsctrl_1__file.pass');
    return v;
  }
}
mixin Mxctrl_1__file on Bsctrl_1__file {
  int pass(int v) {
    p('fixture.dart:285:7 Mxctrl_1__file.pass');
    return super.pass(v);
  }
}
class ABctrl_1__file = Bsctrl_1__file with Mxctrl_1__file;

void ctrl_1__file() {
  p('fixture.dart:292:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:298:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:305:7 Bsctrl_1__closure.pass');
    return v;
  }
}
mixin Mxctrl_1__closure on Bsctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:311:7 Mxctrl_1__closure.pass');
    return super.pass(v);
  }
}
class ABctrl_1__closure = Bsctrl_1__closure with Mxctrl_1__closure;

void ctrl_1__closure() {
  p('fixture.dart:318:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:321:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

class Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:333:7 Bsctrl_1__iface.pass');
    return v;
  }
}
mixin Mxctrl_1__iface on Bsctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:339:7 Mxctrl_1__iface.pass');
    return super.pass(v);
  }
}
class ABctrl_1__iface = Bsctrl_1__iface with Mxctrl_1__iface;

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:351:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:361:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:369:7 Bsctrl_1__field.pass');
    return v;
  }
}
mixin Mxctrl_1__field on Bsctrl_1__field {
  int pass(int v) {
    p('fixture.dart:375:7 Mxctrl_1__field.pass');
    return super.pass(v);
  }
}
class ABctrl_1__field = Bsctrl_1__field with Mxctrl_1__field;

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:386:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:400:7 Bsctrl_1__elem.pass');
    return v;
  }
}
mixin Mxctrl_1__elem on Bsctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:406:7 Mxctrl_1__elem.pass');
    return super.pass(v);
  }
}
class ABctrl_1__elem = Bsctrl_1__elem with Mxctrl_1__elem;

void ctrl_1__elem() {
  p('fixture.dart:413:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg_string__call {
  String pass(String v) {
    p('fixture.dart:426:10 Bsflow_alias_mixin_super_arg_string__call.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__call on Bsflow_alias_mixin_super_arg_string__call {
  String pass(String v) {
    p('fixture.dart:432:10 Mxflow_alias_mixin_super_arg_string__call.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__call = Bsflow_alias_mixin_super_arg_string__call with Mxflow_alias_mixin_super_arg_string__call;

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:439:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__call();
  final r = h.pass(a);
  sinkString(r);
}

void flow_alias_mixin_super_arg_string__call() {
  p('fixture.dart:448:6 flow_alias_mixin_super_arg_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__generic {
  String pass(String v) {
    p('fixture.dart:455:10 Bsflow_alias_mixin_super_arg_string__generic.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__generic on Bsflow_alias_mixin_super_arg_string__generic {
  String pass(String v) {
    p('fixture.dart:461:10 Mxflow_alias_mixin_super_arg_string__generic.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__generic = Bsflow_alias_mixin_super_arg_string__generic with Mxflow_alias_mixin_super_arg_string__generic;

void flow_alias_mixin_super_arg_string__generic() {
  p('fixture.dart:468:6 flow_alias_mixin_super_arg_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:474:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__generic();
  final r = h.pass(a);
  sinkString(r);
}

class Bsflow_alias_mixin_super_arg_string__file {
  String pass(String v) {
    p('fixture.dart:485:10 Bsflow_alias_mixin_super_arg_string__file.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__file on Bsflow_alias_mixin_super_arg_string__file {
  String pass(String v) {
    p('fixture.dart:491:10 Mxflow_alias_mixin_super_arg_string__file.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__file = Bsflow_alias_mixin_super_arg_string__file with Mxflow_alias_mixin_super_arg_string__file;

void flow_alias_mixin_super_arg_string__file() {
  p('fixture.dart:498:6 flow_alias_mixin_super_arg_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_alias_mixin_super_arg_string__pkg() {
  p('fixture.dart:504:6 flow_alias_mixin_super_arg_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__closure {
  String pass(String v) {
    p('fixture.dart:511:10 Bsflow_alias_mixin_super_arg_string__closure.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__closure on Bsflow_alias_mixin_super_arg_string__closure {
  String pass(String v) {
    p('fixture.dart:517:10 Mxflow_alias_mixin_super_arg_string__closure.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__closure = Bsflow_alias_mixin_super_arg_string__closure with Mxflow_alias_mixin_super_arg_string__closure;

void flow_alias_mixin_super_arg_string__closure() {
  p('fixture.dart:524:6 flow_alias_mixin_super_arg_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:527:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

class Bsflow_alias_mixin_super_arg_string__iface {
  String pass(String v) {
    p('fixture.dart:539:10 Bsflow_alias_mixin_super_arg_string__iface.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__iface on Bsflow_alias_mixin_super_arg_string__iface {
  String pass(String v) {
    p('fixture.dart:545:10 Mxflow_alias_mixin_super_arg_string__iface.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__iface = Bsflow_alias_mixin_super_arg_string__iface with Mxflow_alias_mixin_super_arg_string__iface;

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:557:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void flow_alias_mixin_super_arg_string__iface() {
  p('fixture.dart:567:6 flow_alias_mixin_super_arg_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__field {
  String pass(String v) {
    p('fixture.dart:575:10 Bsflow_alias_mixin_super_arg_string__field.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__field on Bsflow_alias_mixin_super_arg_string__field {
  String pass(String v) {
    p('fixture.dart:581:10 Mxflow_alias_mixin_super_arg_string__field.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__field = Bsflow_alias_mixin_super_arg_string__field with Mxflow_alias_mixin_super_arg_string__field;

class CtxBoxSE {
  String f = "";
}

void flow_alias_mixin_super_arg_string__field() {
  p('fixture.dart:592:6 flow_alias_mixin_super_arg_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__field();
  final r = h.pass(a);
  sinkString(r);
}

class Bsflow_alias_mixin_super_arg_string__elem {
  String pass(String v) {
    p('fixture.dart:606:10 Bsflow_alias_mixin_super_arg_string__elem.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__elem on Bsflow_alias_mixin_super_arg_string__elem {
  String pass(String v) {
    p('fixture.dart:612:10 Mxflow_alias_mixin_super_arg_string__elem.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__elem = Bsflow_alias_mixin_super_arg_string__elem with Mxflow_alias_mixin_super_arg_string__elem;

void flow_alias_mixin_super_arg_string__elem() {
  p('fixture.dart:619:6 flow_alias_mixin_super_arg_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__elem();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__call {
  String pass(String v) {
    p('fixture.dart:632:10 Bsctrl_2__call.pass');
    return v;
  }
}
mixin Mxctrl_2__call on Bsctrl_2__call {
  String pass(String v) {
    p('fixture.dart:638:10 Mxctrl_2__call.pass');
    return super.pass(v);
  }
}
class ABctrl_2__call = Bsctrl_2__call with Mxctrl_2__call;

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:645:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__call();
  final r = h.pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:654:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

class Bsctrl_2__generic {
  String pass(String v) {
    p('fixture.dart:661:10 Bsctrl_2__generic.pass');
    return v;
  }
}
mixin Mxctrl_2__generic on Bsctrl_2__generic {
  String pass(String v) {
    p('fixture.dart:667:10 Mxctrl_2__generic.pass');
    return super.pass(v);
  }
}
class ABctrl_2__generic = Bsctrl_2__generic with Mxctrl_2__generic;

void ctrl_2__generic() {
  p('fixture.dart:674:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:680:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__generic();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__file {
  String pass(String v) {
    p('fixture.dart:691:10 Bsctrl_2__file.pass');
    return v;
  }
}
mixin Mxctrl_2__file on Bsctrl_2__file {
  String pass(String v) {
    p('fixture.dart:697:10 Mxctrl_2__file.pass');
    return super.pass(v);
  }
}
class ABctrl_2__file = Bsctrl_2__file with Mxctrl_2__file;

void ctrl_2__file() {
  p('fixture.dart:704:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:710:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

class Bsctrl_2__closure {
  String pass(String v) {
    p('fixture.dart:717:10 Bsctrl_2__closure.pass');
    return v;
  }
}
mixin Mxctrl_2__closure on Bsctrl_2__closure {
  String pass(String v) {
    p('fixture.dart:723:10 Mxctrl_2__closure.pass');
    return super.pass(v);
  }
}
class ABctrl_2__closure = Bsctrl_2__closure with Mxctrl_2__closure;

void ctrl_2__closure() {
  p('fixture.dart:730:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:733:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

class Bsctrl_2__iface {
  String pass(String v) {
    p('fixture.dart:745:10 Bsctrl_2__iface.pass');
    return v;
  }
}
mixin Mxctrl_2__iface on Bsctrl_2__iface {
  String pass(String v) {
    p('fixture.dart:751:10 Mxctrl_2__iface.pass');
    return super.pass(v);
  }
}
class ABctrl_2__iface = Bsctrl_2__iface with Mxctrl_2__iface;

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:763:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:773:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class Bsctrl_2__field {
  String pass(String v) {
    p('fixture.dart:781:10 Bsctrl_2__field.pass');
    return v;
  }
}
mixin Mxctrl_2__field on Bsctrl_2__field {
  String pass(String v) {
    p('fixture.dart:787:10 Mxctrl_2__field.pass');
    return super.pass(v);
  }
}
class ABctrl_2__field = Bsctrl_2__field with Mxctrl_2__field;

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:798:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__field();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__elem {
  String pass(String v) {
    p('fixture.dart:812:10 Bsctrl_2__elem.pass');
    return v;
  }
}
mixin Mxctrl_2__elem on Bsctrl_2__elem {
  String pass(String v) {
    p('fixture.dart:818:10 Mxctrl_2__elem.pass');
    return super.pass(v);
  }
}
class ABctrl_2__elem = Bsctrl_2__elem with Mxctrl_2__elem;

void ctrl_2__elem() {
  p('fixture.dart:825:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__elem();
  final r = h.pass(a);
  sinkString(r);
}

class Bsflow_alias_mixin_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:838:7 Bsflow_alias_mixin_super_arg__mixin.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__mixin on Bsflow_alias_mixin_super_arg__mixin {
  int pass(int v) {
    p('fixture.dart:844:7 Mxflow_alias_mixin_super_arg__mixin.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__mixin = Bsflow_alias_mixin_super_arg__mixin with Mxflow_alias_mixin_super_arg__mixin;

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:852:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = ABflow_alias_mixin_super_arg__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_alias_mixin_super_arg__mixin() {
  p('fixture.dart:864:6 flow_alias_mixin_super_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

class Bsctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:872:7 Bsctrl_1__mixin.pass');
    return v;
  }
}
mixin Mxctrl_1__mixin on Bsctrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:878:7 Mxctrl_1__mixin.pass');
    return super.pass(v);
  }
}
class ABctrl_1__mixin = Bsctrl_1__mixin with Mxctrl_1__mixin;

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:886:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = ABctrl_1__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:898:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

class Bsflow_alias_mixin_super_arg_string__mixin {
  String pass(String v) {
    p('fixture.dart:906:10 Bsflow_alias_mixin_super_arg_string__mixin.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__mixin on Bsflow_alias_mixin_super_arg_string__mixin {
  String pass(String v) {
    p('fixture.dart:912:10 Mxflow_alias_mixin_super_arg_string__mixin.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__mixin = Bsflow_alias_mixin_super_arg_string__mixin with Mxflow_alias_mixin_super_arg_string__mixin;

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:920:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = ABflow_alias_mixin_super_arg_string__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_alias_mixin_super_arg_string__mixin() {
  p('fixture.dart:932:6 flow_alias_mixin_super_arg_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

class Bsctrl_2__mixin {
  String pass(String v) {
    p('fixture.dart:940:10 Bsctrl_2__mixin.pass');
    return v;
  }
}
mixin Mxctrl_2__mixin on Bsctrl_2__mixin {
  String pass(String v) {
    p('fixture.dart:946:10 Mxctrl_2__mixin.pass');
    return super.pass(v);
  }
}
class ABctrl_2__mixin = Bsctrl_2__mixin with Mxctrl_2__mixin;

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:954:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = ABctrl_2__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:966:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_alias_mixin_super_arg__call': flow_alias_mixin_super_arg__call, 'flow_alias_mixin_super_arg__generic': flow_alias_mixin_super_arg__generic, 'flow_alias_mixin_super_arg__file': flow_alias_mixin_super_arg__file, 'flow_alias_mixin_super_arg__pkg': flow_alias_mixin_super_arg__pkg, 'flow_alias_mixin_super_arg__closure': flow_alias_mixin_super_arg__closure, 'flow_alias_mixin_super_arg__iface': flow_alias_mixin_super_arg__iface, 'flow_alias_mixin_super_arg__field': flow_alias_mixin_super_arg__field, 'flow_alias_mixin_super_arg__elem': flow_alias_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_alias_mixin_super_arg_string__call': flow_alias_mixin_super_arg_string__call, 'flow_alias_mixin_super_arg_string__generic': flow_alias_mixin_super_arg_string__generic, 'flow_alias_mixin_super_arg_string__file': flow_alias_mixin_super_arg_string__file, 'flow_alias_mixin_super_arg_string__pkg': flow_alias_mixin_super_arg_string__pkg, 'flow_alias_mixin_super_arg_string__closure': flow_alias_mixin_super_arg_string__closure, 'flow_alias_mixin_super_arg_string__iface': flow_alias_mixin_super_arg_string__iface, 'flow_alias_mixin_super_arg_string__field': flow_alias_mixin_super_arg_string__field, 'flow_alias_mixin_super_arg_string__elem': flow_alias_mixin_super_arg_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_alias_mixin_super_arg__mixin': flow_alias_mixin_super_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_alias_mixin_super_arg_string__mixin': flow_alias_mixin_super_arg_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
