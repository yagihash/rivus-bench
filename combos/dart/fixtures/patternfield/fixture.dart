import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_patfield_second__call {
  final int first;
  final int second;
  const Pairflow_patfield_second__call(this.first, this.second);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:16:6 ctxCallI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__call(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__call(second: var v)) {
    sink(v);
  }
}

void flow_patfield_second__call() {
  p('fixture.dart:27:6 flow_patfield_second__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

class Pairflow_patfield_second__generic {
  final int first;
  final int second;
  const Pairflow_patfield_second__generic(this.first, this.second);
}

void flow_patfield_second__generic() {
  p('fixture.dart:39:6 flow_patfield_second__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:45:6 ctxGenI');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__generic(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__generic(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second__closure {
  final int first;
  final int second;
  const Pairflow_patfield_second__closure(this.first, this.second);
}

void flow_patfield_second__closure() {
  p('fixture.dart:63:6 flow_patfield_second__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:66:17 func-lit');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__closure(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__closure(second: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

class Pairflow_patfield_second__iface {
  final int first;
  final int second;
  const Pairflow_patfield_second__iface(this.first, this.second);
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:90:8 CtxImplI.run');
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__iface(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__iface(second: var v)) {
      sink(v);
    }
  }
}

void flow_patfield_second__iface() {
  p('fixture.dart:102:6 flow_patfield_second__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class Pairflow_patfield_second__field {
  final int first;
  final int second;
  const Pairflow_patfield_second__field(this.first, this.second);
}

class CtxBoxI {
  int f = 0;
}

void flow_patfield_second__field() {
  p('fixture.dart:119:6 flow_patfield_second__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__field(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__field(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second__elem {
  final int first;
  final int second;
  const Pairflow_patfield_second__elem(this.first, this.second);
}

void flow_patfield_second__elem() {
  p('fixture.dart:140:6 flow_patfield_second__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__elem(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__elem(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__call {
  final int first;
  final int second;
  const Pairctrl_1__call(this.first, this.second);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:160:6 ctxCallC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__call(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__call(second: var v)) {
    sink(v);
  }
}

void ctrl_1__call() {
  p('fixture.dart:171:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Pairctrl_1__generic {
  final int first;
  final int second;
  const Pairctrl_1__generic(this.first, this.second);
}

void ctrl_1__generic() {
  p('fixture.dart:183:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:189:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__generic(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__generic(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__closure {
  final int first;
  final int second;
  const Pairctrl_1__closure(this.first, this.second);
}

void ctrl_1__closure() {
  p('fixture.dart:207:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:210:17 func-lit');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__closure(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__closure(second: var v)) {
      sink(v);
    }
  };
  ctxCl();
}

class Pairctrl_1__iface {
  final int first;
  final int second;
  const Pairctrl_1__iface(this.first, this.second);
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:234:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__iface(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__iface(second: var v)) {
      sink(v);
    }
  }
}

void ctrl_1__iface() {
  p('fixture.dart:246:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Pairctrl_1__field {
  final int first;
  final int second;
  const Pairctrl_1__field(this.first, this.second);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:263:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__field(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__field(second: var v)) {
    sink(v);
  }
}

class Pairctrl_1__elem {
  final int first;
  final int second;
  const Pairctrl_1__elem(this.first, this.second);
}

void ctrl_1__elem() {
  p('fixture.dart:284:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__elem(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__elem(second: var v)) {
    sink(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__call': flow_patfield_second__call, 'flow_patfield_second__generic': flow_patfield_second__generic, 'flow_patfield_second__closure': flow_patfield_second__closure, 'flow_patfield_second__iface': flow_patfield_second__iface, 'flow_patfield_second__field': flow_patfield_second__field, 'flow_patfield_second__elem': flow_patfield_second__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
