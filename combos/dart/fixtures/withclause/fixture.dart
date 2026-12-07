import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

mixin Wmflow_mixin_super_arg__call {
  int pass(int v) {
    p('fixture.dart:14:7 Wmflow_mixin_super_arg__call.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__call with Wmflow_mixin_super_arg__call {}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:22:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__call();
  final r = h.pass(a);
  sink(r);
}

void flow_mixin_super_arg__call() {
  p('fixture.dart:31:6 flow_mixin_super_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

mixin Wmflow_mixin_super_arg__generic {
  int pass(int v) {
    p('fixture.dart:38:7 Wmflow_mixin_super_arg__generic.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__generic with Wmflow_mixin_super_arg__generic {}

void flow_mixin_super_arg__generic() {
  p('fixture.dart:46:6 flow_mixin_super_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:52:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__file {
  int pass(int v) {
    p('fixture.dart:63:7 Wmflow_mixin_super_arg__file.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__file with Wmflow_mixin_super_arg__file {}

void flow_mixin_super_arg__file() {
  p('fixture.dart:71:6 flow_mixin_super_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_mixin_super_arg__pkg() {
  p('fixture.dart:77:6 flow_mixin_super_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

mixin Wmflow_mixin_super_arg__closure {
  int pass(int v) {
    p('fixture.dart:84:7 Wmflow_mixin_super_arg__closure.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__closure with Wmflow_mixin_super_arg__closure {}

void flow_mixin_super_arg__closure() {
  p('fixture.dart:92:6 flow_mixin_super_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:95:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmflow_mixin_super_arg__iface {
  int pass(int v) {
    p('fixture.dart:107:7 Wmflow_mixin_super_arg__iface.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__iface with Wmflow_mixin_super_arg__iface {}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Whflow_mixin_super_arg__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void flow_mixin_super_arg__iface() {
  p('fixture.dart:130:6 flow_mixin_super_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

mixin Wmflow_mixin_super_arg__field {
  int pass(int v) {
    p('fixture.dart:138:7 Wmflow_mixin_super_arg__field.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__field with Wmflow_mixin_super_arg__field {}

class CtxBoxE {
  int f = 0;
}

void flow_mixin_super_arg__field() {
  p('fixture.dart:150:6 flow_mixin_super_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg__elem {
  int pass(int v) {
    p('fixture.dart:164:7 Wmflow_mixin_super_arg__elem.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__elem with Wmflow_mixin_super_arg__elem {}

void flow_mixin_super_arg__elem() {
  p('fixture.dart:172:6 flow_mixin_super_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__elem();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__call {
  int pass(int v) {
    p('fixture.dart:185:7 Wmctrl_1__call.pass');
    return v;
  }
}

class Whctrl_1__call with Wmctrl_1__call {}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:193:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__call();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:202:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

mixin Wmctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:209:7 Wmctrl_1__generic.pass');
    return v;
  }
}

class Whctrl_1__generic with Wmctrl_1__generic {}

void ctrl_1__generic() {
  p('fixture.dart:217:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:223:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__generic();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__file {
  int pass(int v) {
    p('fixture.dart:234:7 Wmctrl_1__file.pass');
    return v;
  }
}

class Whctrl_1__file with Wmctrl_1__file {}

void ctrl_1__file() {
  p('fixture.dart:242:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:248:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

mixin Wmctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:255:7 Wmctrl_1__closure.pass');
    return v;
  }
}

class Whctrl_1__closure with Wmctrl_1__closure {}

void ctrl_1__closure() {
  p('fixture.dart:263:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:266:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__closure();
    final r = h.pass(a);
    sink(r);
  };
  ctxCl();
}

mixin Wmctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:278:7 Wmctrl_1__iface.pass');
    return v;
  }
}

class Whctrl_1__iface with Wmctrl_1__iface {}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:291:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Whctrl_1__iface();
    final r = h.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:301:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

mixin Wmctrl_1__field {
  int pass(int v) {
    p('fixture.dart:309:7 Wmctrl_1__field.pass');
    return v;
  }
}

class Whctrl_1__field with Wmctrl_1__field {}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:321:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__field();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:335:7 Wmctrl_1__elem.pass');
    return v;
  }
}

class Whctrl_1__elem with Wmctrl_1__elem {}

void ctrl_1__elem() {
  p('fixture.dart:343:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__elem();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_super_arg__call': flow_mixin_super_arg__call, 'flow_mixin_super_arg__generic': flow_mixin_super_arg__generic, 'flow_mixin_super_arg__file': flow_mixin_super_arg__file, 'flow_mixin_super_arg__pkg': flow_mixin_super_arg__pkg, 'flow_mixin_super_arg__closure': flow_mixin_super_arg__closure, 'flow_mixin_super_arg__iface': flow_mixin_super_arg__iface, 'flow_mixin_super_arg__field': flow_mixin_super_arg__field, 'flow_mixin_super_arg__elem': flow_mixin_super_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
