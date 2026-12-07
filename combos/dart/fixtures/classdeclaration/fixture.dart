import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Heldflow_class_method_arg__call {
  int give(int v) {
    p('fixture.dart:14:7 Heldflow_class_method_arg__call.give');
    return v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__call();
  final r = h.give(a);
  sink(r);
}

void flow_class_method_arg__call() {
  p('fixture.dart:29:6 flow_class_method_arg__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Heldflow_class_method_arg__generic {
  int give(int v) {
    p('fixture.dart:36:7 Heldflow_class_method_arg__generic.give');
    return v;
  }
}

void flow_class_method_arg__generic() {
  p('fixture.dart:42:6 flow_class_method_arg__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__generic();
  final r = h.give(a);
  sink(r);
}

class Heldflow_class_method_arg__file {
  int give(int v) {
    p('fixture.dart:59:7 Heldflow_class_method_arg__file.give');
    return v;
  }
}

void flow_class_method_arg__file() {
  p('fixture.dart:65:6 flow_class_method_arg__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_class_method_arg__pkg() {
  p('fixture.dart:71:6 flow_class_method_arg__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Heldflow_class_method_arg__closure {
  int give(int v) {
    p('fixture.dart:78:7 Heldflow_class_method_arg__closure.give');
    return v;
  }
}

void flow_class_method_arg__closure() {
  p('fixture.dart:84:6 flow_class_method_arg__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__closure();
    final r = h.give(a);
    sink(r);
  };
  ctxCl();
}

class Heldflow_class_method_arg__iface {
  int give(int v) {
    p('fixture.dart:99:7 Heldflow_class_method_arg__iface.give');
    return v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:110:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final h = Heldflow_class_method_arg__iface();
    final r = h.give(a);
    sink(r);
  }
}

void flow_class_method_arg__iface() {
  p('fixture.dart:120:6 flow_class_method_arg__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Heldflow_class_method_arg__field {
  int give(int v) {
    p('fixture.dart:128:7 Heldflow_class_method_arg__field.give');
    return v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_class_method_arg__field() {
  p('fixture.dart:138:6 flow_class_method_arg__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__field();
  final r = h.give(a);
  sink(r);
}

class Heldflow_class_method_arg__elem {
  int give(int v) {
    p('fixture.dart:152:7 Heldflow_class_method_arg__elem.give');
    return v;
  }
}

void flow_class_method_arg__elem() {
  p('fixture.dart:158:6 flow_class_method_arg__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__elem();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1__call {
  int give(int v) {
    p('fixture.dart:171:7 Heldctrl_1__call.give');
    return v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:177:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__call();
  final r = h.give(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Heldctrl_1__generic {
  int give(int v) {
    p('fixture.dart:193:7 Heldctrl_1__generic.give');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:199:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:205:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__generic();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1__file {
  int give(int v) {
    p('fixture.dart:216:7 Heldctrl_1__file.give');
    return v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:222:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:228:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Heldctrl_1__closure {
  int give(int v) {
    p('fixture.dart:235:7 Heldctrl_1__closure.give');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:241:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:244:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__closure();
    final r = h.give(a);
    sink(r);
  };
  ctxCl();
}

class Heldctrl_1__iface {
  int give(int v) {
    p('fixture.dart:256:7 Heldctrl_1__iface.give');
    return v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:267:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final h = Heldctrl_1__iface();
    final r = h.give(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:277:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Heldctrl_1__field {
  int give(int v) {
    p('fixture.dart:285:7 Heldctrl_1__field.give');
    return v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:295:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__field();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1__elem {
  int give(int v) {
    p('fixture.dart:309:7 Heldctrl_1__elem.give');
    return v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:315:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__elem();
  final r = h.give(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_class_method_arg__call': flow_class_method_arg__call, 'flow_class_method_arg__generic': flow_class_method_arg__generic, 'flow_class_method_arg__file': flow_class_method_arg__file, 'flow_class_method_arg__pkg': flow_class_method_arg__pkg, 'flow_class_method_arg__closure': flow_class_method_arg__closure, 'flow_class_method_arg__iface': flow_class_method_arg__iface, 'flow_class_method_arg__field': flow_class_method_arg__field, 'flow_class_method_arg__elem': flow_class_method_arg__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
