import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result__call {
  int pass(int v) {
    p('fixture.dart:14:7 Mtflow_method_arg_result__call.pass');
    return v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:20:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__call();
  final r = o.pass(a);
  sink(r);
}

void flow_method_arg_result__call() {
  p('fixture.dart:29:6 flow_method_arg_result__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Mtflow_method_arg_result__generic {
  int pass(int v) {
    p('fixture.dart:36:7 Mtflow_method_arg_result__generic.pass');
    return v;
  }
}

void flow_method_arg_result__generic() {
  p('fixture.dart:42:6 flow_method_arg_result__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__generic();
  final r = o.pass(a);
  sink(r);
}

class Mtflow_method_arg_result__file {
  int pass(int v) {
    p('fixture.dart:59:7 Mtflow_method_arg_result__file.pass');
    return v;
  }
}

void flow_method_arg_result__file() {
  p('fixture.dart:65:6 flow_method_arg_result__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_method_arg_result__pkg() {
  p('fixture.dart:71:6 flow_method_arg_result__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Mtflow_method_arg_result__closure {
  int pass(int v) {
    p('fixture.dart:78:7 Mtflow_method_arg_result__closure.pass');
    return v;
  }
}

void flow_method_arg_result__closure() {
  p('fixture.dart:84:6 flow_method_arg_result__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Mtflow_method_arg_result__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Mtflow_method_arg_result__iface {
  int pass(int v) {
    p('fixture.dart:99:7 Mtflow_method_arg_result__iface.pass');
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
    final o = Mtflow_method_arg_result__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void flow_method_arg_result__iface() {
  p('fixture.dart:120:6 flow_method_arg_result__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Mtflow_method_arg_result__field {
  int pass(int v) {
    p('fixture.dart:128:7 Mtflow_method_arg_result__field.pass');
    return v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_method_arg_result__field() {
  p('fixture.dart:138:6 flow_method_arg_result__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__field();
  final r = o.pass(a);
  sink(r);
}

class Mtflow_method_arg_result__elem {
  int pass(int v) {
    p('fixture.dart:152:7 Mtflow_method_arg_result__elem.pass');
    return v;
  }
}

void flow_method_arg_result__elem() {
  p('fixture.dart:158:6 flow_method_arg_result__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__elem();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1__call {
  int pass(int v) {
    p('fixture.dart:171:7 Mtctrl_1__call.pass');
    return v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:177:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__call();
  final r = o.pass(a);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:186:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Mtctrl_1__generic {
  int pass(int v) {
    p('fixture.dart:193:7 Mtctrl_1__generic.pass');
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
  final o = Mtctrl_1__generic();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1__file {
  int pass(int v) {
    p('fixture.dart:216:7 Mtctrl_1__file.pass');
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

class Mtctrl_1__closure {
  int pass(int v) {
    p('fixture.dart:235:7 Mtctrl_1__closure.pass');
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
    final o = Mtctrl_1__closure();
    final r = o.pass(a);
    sink(r);
  };
  ctxCl();
}

class Mtctrl_1__iface {
  int pass(int v) {
    p('fixture.dart:256:7 Mtctrl_1__iface.pass');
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
    final o = Mtctrl_1__iface();
    final r = o.pass(a);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:277:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Mtctrl_1__field {
  int pass(int v) {
    p('fixture.dart:285:7 Mtctrl_1__field.pass');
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
  final o = Mtctrl_1__field();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1__elem {
  int pass(int v) {
    p('fixture.dart:309:7 Mtctrl_1__elem.pass');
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
  final o = Mtctrl_1__elem();
  final r = o.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result__call': flow_method_arg_result__call, 'flow_method_arg_result__generic': flow_method_arg_result__generic, 'flow_method_arg_result__file': flow_method_arg_result__file, 'flow_method_arg_result__pkg': flow_method_arg_result__pkg, 'flow_method_arg_result__closure': flow_method_arg_result__closure, 'flow_method_arg_result__iface': flow_method_arg_result__iface, 'flow_method_arg_result__field': flow_method_arg_result__field, 'flow_method_arg_result__elem': flow_method_arg_result__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
