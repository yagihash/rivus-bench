import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Passflow_mixin_method_arg__call {
  int pass(int x) {
    p('fixture.dart:14:7 Passflow_mixin_method_arg__call.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__call with Passflow_mixin_method_arg__call {}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:21:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__call();
  final r = h.pass(a);
  return r;
}

void flow_mixin_method_arg__call() {
  p('fixture.dart:30:6 flow_mixin_method_arg__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__generic {
  int pass(int x) {
    p('fixture.dart:38:7 Passflow_mixin_method_arg__generic.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__generic with Passflow_mixin_method_arg__generic {}

void flow_mixin_method_arg__generic() {
  p('fixture.dart:45:6 flow_mixin_method_arg__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__generic();
  final r = h.pass(a);
  return r;
}

mixin Passflow_mixin_method_arg__file {
  int pass(int x) {
    p('fixture.dart:63:7 Passflow_mixin_method_arg__file.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__file with Passflow_mixin_method_arg__file {}

void flow_mixin_method_arg__file() {
  p('fixture.dart:70:6 flow_mixin_method_arg__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_mixin_method_arg__pkg() {
  p('fixture.dart:77:6 flow_mixin_method_arg__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__closure {
  int pass(int x) {
    p('fixture.dart:85:7 Passflow_mixin_method_arg__closure.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__closure with Passflow_mixin_method_arg__closure {}

void flow_mixin_method_arg__closure() {
  p('fixture.dart:92:6 flow_mixin_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__iface {
  int pass(int x) {
    p('fixture.dart:108:7 Passflow_mixin_method_arg__iface.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__iface with Passflow_mixin_method_arg__iface {}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:120:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__iface();
    final r = h.pass(a);
    return r;
  }
}

void flow_mixin_method_arg__iface() {
  p('fixture.dart:130:6 flow_mixin_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

mixin Passflow_mixin_method_arg__field {
  int pass(int x) {
    p('fixture.dart:139:7 Passflow_mixin_method_arg__field.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__field with Passflow_mixin_method_arg__field {}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:149:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void flow_mixin_method_arg__field() {
  p('fixture.dart:159:6 flow_mixin_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__elem {
  int pass(int x) {
    p('fixture.dart:169:7 Passflow_mixin_method_arg__elem.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__elem with Passflow_mixin_method_arg__elem {}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:176:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__elem();
  final r = h.pass(a);
  return <int>[r];
}

void flow_mixin_method_arg__elem() {
  p('fixture.dart:185:6 flow_mixin_method_arg__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin Passctrl_1__call {
  int pass(int x) {
    p('fixture.dart:194:7 Passctrl_1__call.pass');
    return x;
  }
}
class Hostctrl_1__call with Passctrl_1__call {}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:201:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__call();
  final r = h.pass(a);
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:210:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

mixin Passctrl_1__generic {
  int pass(int x) {
    p('fixture.dart:218:7 Passctrl_1__generic.pass');
    return x;
  }
}
class Hostctrl_1__generic with Passctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:225:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:232:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__generic();
  final r = h.pass(a);
  return r;
}

mixin Passctrl_1__file {
  int pass(int x) {
    p('fixture.dart:243:7 Passctrl_1__file.pass');
    return x;
  }
}
class Hostctrl_1__file with Passctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:250:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:257:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

mixin Passctrl_1__closure {
  int pass(int x) {
    p('fixture.dart:265:7 Passctrl_1__closure.pass');
    return x;
  }
}
class Hostctrl_1__closure with Passctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:272:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:275:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__closure();
    final r = h.pass(a);
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

mixin Passctrl_1__iface {
  int pass(int x) {
    p('fixture.dart:288:7 Passctrl_1__iface.pass');
    return x;
  }
}
class Hostctrl_1__iface with Passctrl_1__iface {}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:300:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__iface();
    final r = h.pass(a);
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:310:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

mixin Passctrl_1__field {
  int pass(int x) {
    p('fixture.dart:319:7 Passctrl_1__field.pass');
    return x;
  }
}
class Hostctrl_1__field with Passctrl_1__field {}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:329:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__field();
    final r = h.pass(a);
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:339:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

mixin Passctrl_1__elem {
  int pass(int x) {
    p('fixture.dart:349:7 Passctrl_1__elem.pass');
    return x;
  }
}
class Hostctrl_1__elem with Passctrl_1__elem {}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:356:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__elem();
  final r = h.pass(a);
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:365:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin Passflow_mixin_method_arg__mixin {
  int pass(int x) {
    p('fixture.dart:374:7 Passflow_mixin_method_arg__mixin.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__mixin with Passflow_mixin_method_arg__mixin {}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:382:7 CtxMixinE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Hostflow_mixin_method_arg__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostE with CtxMixinE {}

void flow_mixin_method_arg__mixin() {
  p('fixture.dart:394:6 flow_mixin_method_arg__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin Passctrl_1__mixin {
  int pass(int x) {
    p('fixture.dart:403:7 Passctrl_1__mixin.pass');
    return x;
  }
}
class Hostctrl_1__mixin with Passctrl_1__mixin {}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:411:7 CtxMixinC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Hostctrl_1__mixin();
    final r = h.pass(a);
    return r;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:423:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_method_arg__call': flow_mixin_method_arg__call, 'flow_mixin_method_arg__generic': flow_mixin_method_arg__generic, 'flow_mixin_method_arg__file': flow_mixin_method_arg__file, 'flow_mixin_method_arg__pkg': flow_mixin_method_arg__pkg, 'flow_mixin_method_arg__closure': flow_mixin_method_arg__closure, 'flow_mixin_method_arg__iface': flow_mixin_method_arg__iface, 'flow_mixin_method_arg__field': flow_mixin_method_arg__field, 'flow_mixin_method_arg__elem': flow_mixin_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_mixin_method_arg__mixin': flow_mixin_method_arg__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
