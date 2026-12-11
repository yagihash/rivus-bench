import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:14:7 Fiflow_mixin_twice__call.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__call on Fiflow_mixin_twice__call {
  int pass(int v) {
    p('fixture.dart:21:7 Seflow_mixin_twice__call.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__call with Fiflow_mixin_twice__call, Seflow_mixin_twice__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:29:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_twice__call() {
  p('fixture.dart:38:6 flow_mixin_twice__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:45:7 Fiflow_mixin_twice__generic.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__generic on Fiflow_mixin_twice__generic {
  int pass(int v) {
    p('fixture.dart:52:7 Seflow_mixin_twice__generic.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__generic with Fiflow_mixin_twice__generic, Seflow_mixin_twice__generic {}

void flow_mixin_twice__generic() {
  p('fixture.dart:60:6 flow_mixin_twice__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:66:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:77:7 Fiflow_mixin_twice__file.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__file on Fiflow_mixin_twice__file {
  int pass(int v) {
    p('fixture.dart:84:7 Seflow_mixin_twice__file.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__file with Fiflow_mixin_twice__file, Seflow_mixin_twice__file {}

void flow_mixin_twice__file() {
  p('fixture.dart:92:6 flow_mixin_twice__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_twice__pkg() {
  p('fixture.dart:98:6 flow_mixin_twice__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

mixin Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:105:7 Fiflow_mixin_twice__closure.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__closure on Fiflow_mixin_twice__closure {
  int pass(int v) {
    p('fixture.dart:112:7 Seflow_mixin_twice__closure.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__closure with Fiflow_mixin_twice__closure, Seflow_mixin_twice__closure {}

void flow_mixin_twice__closure() {
  p('fixture.dart:120:6 flow_mixin_twice__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:123:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:135:7 Fiflow_mixin_twice__iface.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__iface on Fiflow_mixin_twice__iface {
  int pass(int v) {
    p('fixture.dart:142:7 Seflow_mixin_twice__iface.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__iface with Fiflow_mixin_twice__iface, Seflow_mixin_twice__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:155:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_twice__iface() {
  p('fixture.dart:165:6 flow_mixin_twice__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:173:7 Fiflow_mixin_twice__field.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__field on Fiflow_mixin_twice__field {
  int pass(int v) {
    p('fixture.dart:180:7 Seflow_mixin_twice__field.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__field with Fiflow_mixin_twice__field, Seflow_mixin_twice__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_twice__field() {
  p('fixture.dart:192:6 flow_mixin_twice__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__field();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:206:7 Fiflow_mixin_twice__elem.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__elem on Fiflow_mixin_twice__elem {
  int pass(int v) {
    p('fixture.dart:213:7 Seflow_mixin_twice__elem.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__elem with Fiflow_mixin_twice__elem, Seflow_mixin_twice__elem {}

void flow_mixin_twice__elem() {
  p('fixture.dart:221:6 flow_mixin_twice__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:234:7 Fictrl_1__call.pass');
    return v;
  }
}

mixin Sectrl_1__call on Fictrl_1__call {
  int pass(int v) {
    p('fixture.dart:241:7 Sectrl_1__call.pass');
    return super.pass(v);
  }
}

class Htctrl_1__call with Fictrl_1__call, Sectrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:249:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:258:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:265:7 Fictrl_1__generic.pass');
    return v;
  }
}

mixin Sectrl_1__generic on Fictrl_1__generic {
  int pass(int v) {
    p('fixture.dart:272:7 Sectrl_1__generic.pass');
    return super.pass(v);
  }
}

class Htctrl_1__generic with Fictrl_1__generic, Sectrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:280:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:286:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:297:7 Fictrl_1__file.pass');
    return v;
  }
}

mixin Sectrl_1__file on Fictrl_1__file {
  int pass(int v) {
    p('fixture.dart:304:7 Sectrl_1__file.pass');
    return super.pass(v);
  }
}

class Htctrl_1__file with Fictrl_1__file, Sectrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:312:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:318:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

mixin Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:325:7 Fictrl_1__closure.pass');
    return v;
  }
}

mixin Sectrl_1__closure on Fictrl_1__closure {
  int pass(int v) {
    p('fixture.dart:332:7 Sectrl_1__closure.pass');
    return super.pass(v);
  }
}

class Htctrl_1__closure with Fictrl_1__closure, Sectrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:340:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:343:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:355:7 Fictrl_1__iface.pass');
    return v;
  }
}

mixin Sectrl_1__iface on Fictrl_1__iface {
  int pass(int v) {
    p('fixture.dart:362:7 Sectrl_1__iface.pass');
    return super.pass(v);
  }
}

class Htctrl_1__iface with Fictrl_1__iface, Sectrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:375:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:385:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:393:7 Fictrl_1__field.pass');
    return v;
  }
}

mixin Sectrl_1__field on Fictrl_1__field {
  int pass(int v) {
    p('fixture.dart:400:7 Sectrl_1__field.pass');
    return super.pass(v);
  }
}

class Htctrl_1__field with Fictrl_1__field, Sectrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:412:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:426:7 Fictrl_1__elem.pass');
    return v;
  }
}

mixin Sectrl_1__elem on Fictrl_1__elem {
  int pass(int v) {
    p('fixture.dart:433:7 Sectrl_1__elem.pass');
    return super.pass(v);
  }
}

class Htctrl_1__elem with Fictrl_1__elem, Sectrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:441:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Fiflow_mixin_twice_string__call {
  String pass(String v) {
    p('fixture.dart:454:10 Fiflow_mixin_twice_string__call.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__call on Fiflow_mixin_twice_string__call {
  String pass(String v) {
    p('fixture.dart:461:10 Seflow_mixin_twice_string__call.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__call with Fiflow_mixin_twice_string__call, Seflow_mixin_twice_string__call {}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:469:6 ctxCallSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Htflow_mixin_twice_string__call();
  final r = h.pass(a);
  sinkString(r);
}

void flow_mixin_twice_string__call() {
  p('fixture.dart:478:6 flow_mixin_twice_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

mixin Fiflow_mixin_twice_string__generic {
  String pass(String v) {
    p('fixture.dart:485:10 Fiflow_mixin_twice_string__generic.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__generic on Fiflow_mixin_twice_string__generic {
  String pass(String v) {
    p('fixture.dart:492:10 Seflow_mixin_twice_string__generic.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__generic with Fiflow_mixin_twice_string__generic, Seflow_mixin_twice_string__generic {}

void flow_mixin_twice_string__generic() {
  p('fixture.dart:500:6 flow_mixin_twice_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:506:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final a = ctxSrc;
  final u = "c20";
  final h = Htflow_mixin_twice_string__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fiflow_mixin_twice_string__file {
  String pass(String v) {
    p('fixture.dart:517:10 Fiflow_mixin_twice_string__file.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__file on Fiflow_mixin_twice_string__file {
  String pass(String v) {
    p('fixture.dart:524:10 Seflow_mixin_twice_string__file.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__file with Fiflow_mixin_twice_string__file, Seflow_mixin_twice_string__file {}

void flow_mixin_twice_string__file() {
  p('fixture.dart:532:6 flow_mixin_twice_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_mixin_twice_string__pkg() {
  p('fixture.dart:538:6 flow_mixin_twice_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

mixin Fiflow_mixin_twice_string__closure {
  String pass(String v) {
    p('fixture.dart:545:10 Fiflow_mixin_twice_string__closure.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__closure on Fiflow_mixin_twice_string__closure {
  String pass(String v) {
    p('fixture.dart:552:10 Seflow_mixin_twice_string__closure.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__closure with Fiflow_mixin_twice_string__closure, Seflow_mixin_twice_string__closure {}

void flow_mixin_twice_string__closure() {
  p('fixture.dart:560:6 flow_mixin_twice_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:563:17 func-lit');
    final a = ctxSrc;
    final u = "c20";
    final h = Htflow_mixin_twice_string__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Fiflow_mixin_twice_string__iface {
  String pass(String v) {
    p('fixture.dart:575:10 Fiflow_mixin_twice_string__iface.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__iface on Fiflow_mixin_twice_string__iface {
  String pass(String v) {
    p('fixture.dart:582:10 Seflow_mixin_twice_string__iface.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__iface with Fiflow_mixin_twice_string__iface, Seflow_mixin_twice_string__iface {}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:595:8 CtxImplSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Htflow_mixin_twice_string__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void flow_mixin_twice_string__iface() {
  p('fixture.dart:605:6 flow_mixin_twice_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

mixin Fiflow_mixin_twice_string__field {
  String pass(String v) {
    p('fixture.dart:613:10 Fiflow_mixin_twice_string__field.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__field on Fiflow_mixin_twice_string__field {
  String pass(String v) {
    p('fixture.dart:620:10 Seflow_mixin_twice_string__field.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__field with Fiflow_mixin_twice_string__field, Seflow_mixin_twice_string__field {}

class CtxBoxSE {
  String f = "";
}

void flow_mixin_twice_string__field() {
  p('fixture.dart:632:6 flow_mixin_twice_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = "c20";
  final h = Htflow_mixin_twice_string__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fiflow_mixin_twice_string__elem {
  String pass(String v) {
    p('fixture.dart:646:10 Fiflow_mixin_twice_string__elem.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__elem on Fiflow_mixin_twice_string__elem {
  String pass(String v) {
    p('fixture.dart:653:10 Seflow_mixin_twice_string__elem.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__elem with Fiflow_mixin_twice_string__elem, Seflow_mixin_twice_string__elem {}

void flow_mixin_twice_string__elem() {
  p('fixture.dart:661:6 flow_mixin_twice_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = "c20";
  final h = Htflow_mixin_twice_string__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fictrl_2__call {
  String pass(String v) {
    p('fixture.dart:674:10 Fictrl_2__call.pass');
    return v;
  }
}

mixin Sectrl_2__call on Fictrl_2__call {
  String pass(String v) {
    p('fixture.dart:681:10 Sectrl_2__call.pass');
    return super.pass(v);
  }
}

class Htctrl_2__call with Fictrl_2__call, Sectrl_2__call {}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:689:6 ctxCallSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Htctrl_2__call();
  final r = h.pass(a);
  sinkString(r);
}

void ctrl_2__call() {
  p('fixture.dart:698:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

mixin Fictrl_2__generic {
  String pass(String v) {
    p('fixture.dart:705:10 Fictrl_2__generic.pass');
    return v;
  }
}

mixin Sectrl_2__generic on Fictrl_2__generic {
  String pass(String v) {
    p('fixture.dart:712:10 Sectrl_2__generic.pass');
    return super.pass(v);
  }
}

class Htctrl_2__generic with Fictrl_2__generic, Sectrl_2__generic {}

void ctrl_2__generic() {
  p('fixture.dart:720:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:726:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final a = "c10";
  final u = ctxSrc;
  final h = Htctrl_2__generic();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fictrl_2__file {
  String pass(String v) {
    p('fixture.dart:737:10 Fictrl_2__file.pass');
    return v;
  }
}

mixin Sectrl_2__file on Fictrl_2__file {
  String pass(String v) {
    p('fixture.dart:744:10 Sectrl_2__file.pass');
    return super.pass(v);
  }
}

class Htctrl_2__file with Fictrl_2__file, Sectrl_2__file {}

void ctrl_2__file() {
  p('fixture.dart:752:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:758:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

mixin Fictrl_2__closure {
  String pass(String v) {
    p('fixture.dart:765:10 Fictrl_2__closure.pass');
    return v;
  }
}

mixin Sectrl_2__closure on Fictrl_2__closure {
  String pass(String v) {
    p('fixture.dart:772:10 Sectrl_2__closure.pass');
    return super.pass(v);
  }
}

class Htctrl_2__closure with Fictrl_2__closure, Sectrl_2__closure {}

void ctrl_2__closure() {
  p('fixture.dart:780:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:783:17 func-lit');
    final a = "c10";
    final u = ctxSrc;
    final h = Htctrl_2__closure();
    final r = h.pass(a);
    sinkString(r);
  };
  ctxCl();
}

mixin Fictrl_2__iface {
  String pass(String v) {
    p('fixture.dart:795:10 Fictrl_2__iface.pass');
    return v;
  }
}

mixin Sectrl_2__iface on Fictrl_2__iface {
  String pass(String v) {
    p('fixture.dart:802:10 Sectrl_2__iface.pass');
    return super.pass(v);
  }
}

class Htctrl_2__iface with Fictrl_2__iface, Sectrl_2__iface {}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:815:8 CtxImplSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Htctrl_2__iface();
    final r = h.pass(a);
    sinkString(r);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:825:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

mixin Fictrl_2__field {
  String pass(String v) {
    p('fixture.dart:833:10 Fictrl_2__field.pass');
    return v;
  }
}

mixin Sectrl_2__field on Fictrl_2__field {
  String pass(String v) {
    p('fixture.dart:840:10 Sectrl_2__field.pass');
    return super.pass(v);
  }
}

class Htctrl_2__field with Fictrl_2__field, Sectrl_2__field {}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:852:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = "c10";
  final u = ctxSrc;
  final h = Htctrl_2__field();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fictrl_2__elem {
  String pass(String v) {
    p('fixture.dart:866:10 Fictrl_2__elem.pass');
    return v;
  }
}

mixin Sectrl_2__elem on Fictrl_2__elem {
  String pass(String v) {
    p('fixture.dart:873:10 Sectrl_2__elem.pass');
    return super.pass(v);
  }
}

class Htctrl_2__elem with Fictrl_2__elem, Sectrl_2__elem {}

void ctrl_2__elem() {
  p('fixture.dart:881:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final a = "c10";
  final u = ctxSrc;
  final h = Htctrl_2__elem();
  final r = h.pass(a);
  sinkString(r);
}

mixin Fiflow_mixin_twice__mixin {
  int pass(int v) {
    p('fixture.dart:894:7 Fiflow_mixin_twice__mixin.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__mixin on Fiflow_mixin_twice__mixin {
  int pass(int v) {
    p('fixture.dart:901:7 Seflow_mixin_twice__mixin.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__mixin with Fiflow_mixin_twice__mixin, Seflow_mixin_twice__mixin {}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:910:8 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Htflow_mixin_twice__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_twice__mixin() {
  p('fixture.dart:922:6 flow_mixin_twice__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin Fictrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:930:7 Fictrl_1__mixin.pass');
    return v;
  }
}

mixin Sectrl_1__mixin on Fictrl_1__mixin {
  int pass(int v) {
    p('fixture.dart:937:7 Sectrl_1__mixin.pass');
    return super.pass(v);
  }
}

class Htctrl_1__mixin with Fictrl_1__mixin, Sectrl_1__mixin {}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:946:8 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Htctrl_1__mixin();
    final r = h.pass(a);
    sink(r);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:958:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin Fiflow_mixin_twice_string__mixin {
  String pass(String v) {
    p('fixture.dart:966:10 Fiflow_mixin_twice_string__mixin.pass');
    return v;
  }
}

mixin Seflow_mixin_twice_string__mixin on Fiflow_mixin_twice_string__mixin {
  String pass(String v) {
    p('fixture.dart:973:10 Seflow_mixin_twice_string__mixin.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice_string__mixin with Fiflow_mixin_twice_string__mixin, Seflow_mixin_twice_string__mixin {}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:982:8 CtxMixinSE.run');
    final a = ctxSrc;
    final u = "c20";
    final h = Htflow_mixin_twice_string__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_mixin_twice_string__mixin() {
  p('fixture.dart:994:6 flow_mixin_twice_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin Fictrl_2__mixin {
  String pass(String v) {
    p('fixture.dart:1002:10 Fictrl_2__mixin.pass');
    return v;
  }
}

mixin Sectrl_2__mixin on Fictrl_2__mixin {
  String pass(String v) {
    p('fixture.dart:1009:10 Sectrl_2__mixin.pass');
    return super.pass(v);
  }
}

class Htctrl_2__mixin with Fictrl_2__mixin, Sectrl_2__mixin {}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:1018:8 CtxMixinSC.run');
    final a = "c10";
    final u = ctxSrc;
    final h = Htctrl_2__mixin();
    final r = h.pass(a);
    sinkString(r);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:1030:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_twice__call': flow_mixin_twice__call, 'flow_mixin_twice__generic': flow_mixin_twice__generic, 'flow_mixin_twice__file': flow_mixin_twice__file, 'flow_mixin_twice__pkg': flow_mixin_twice__pkg, 'flow_mixin_twice__closure': flow_mixin_twice__closure, 'flow_mixin_twice__iface': flow_mixin_twice__iface, 'flow_mixin_twice__field': flow_mixin_twice__field, 'flow_mixin_twice__elem': flow_mixin_twice__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_twice_string__call': flow_mixin_twice_string__call, 'flow_mixin_twice_string__generic': flow_mixin_twice_string__generic, 'flow_mixin_twice_string__file': flow_mixin_twice_string__file, 'flow_mixin_twice_string__pkg': flow_mixin_twice_string__pkg, 'flow_mixin_twice_string__closure': flow_mixin_twice_string__closure, 'flow_mixin_twice_string__iface': flow_mixin_twice_string__iface, 'flow_mixin_twice_string__field': flow_mixin_twice_string__field, 'flow_mixin_twice_string__elem': flow_mixin_twice_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_mixin_twice__mixin': flow_mixin_twice__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_mixin_twice_string__mixin': flow_mixin_twice_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
