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

int ctxCallI(int ctxSrc) {
  p('fixture.dart:16:5 ctxCallI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__call(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__call(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

void flow_patfield_second__call() {
  p('fixture.dart:29:6 flow_patfield_second__call');
  final ctxS = source();
  final ctxR = ctxCallI(ctxS);
  sink(ctxR);
}

class Pairflow_patfield_second__generic {
  final int first;
  final int second;
  const Pairflow_patfield_second__generic(this.first, this.second);
}

void flow_patfield_second__generic() {
  p('fixture.dart:42:6 flow_patfield_second__generic');
  final ctxS = source();
  final ctxR = ctxGenI(ctxS);
  sink(ctxR);
}

int ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:49:5 ctxGenI');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__generic(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__generic(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

class Pairflow_patfield_second__closure {
  final int first;
  final int second;
  const Pairflow_patfield_second__closure(this.first, this.second);
}

void flow_patfield_second__closure() {
  p('fixture.dart:69:6 flow_patfield_second__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:72:17 func-lit');
    var ctxRes = 0;
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__closure(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__closure(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pairflow_patfield_second__iface {
  final int first;
  final int second;
  const Pairflow_patfield_second__iface(this.first, this.second);
}

abstract class CtxRunnerI {
  int run(int src);
}

class CtxImplI implements CtxRunnerI {
  int run(int ctxSrc) {
    p('fixture.dart:99:7 CtxImplI.run');
    var ctxRes = 0;
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__iface(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__iface(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void flow_patfield_second__iface() {
  p('fixture.dart:113:6 flow_patfield_second__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pairflow_patfield_second__field {
  final int first;
  final int second;
  const Pairflow_patfield_second__field(this.first, this.second);
}

class CtxBoxI {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:130:8 CtxBoxI.run');
    var ctxRes = 0;
    final a = 10;
    final b = ctxSrc;
    final pr = Pairflow_patfield_second__field(a, b);
    final u = 30;
    if (pr case Pairflow_patfield_second__field(second: var v)) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void flow_patfield_second__field() {
  p('fixture.dart:144:6 flow_patfield_second__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pairflow_patfield_second__elem {
  final int first;
  final int second;
  const Pairflow_patfield_second__elem(this.first, this.second);
}

List<int> ctxElemI(int ctxSrc) {
  p('fixture.dart:159:11 ctxElemI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__elem(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__elem(second: var v)) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void flow_patfield_second__elem() {
  p('fixture.dart:172:6 flow_patfield_second__elem');
  final ctxS = source();
  final ctxE = ctxElemI(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Pairctrl_1__call {
  final int first;
  final int second;
  const Pairctrl_1__call(this.first, this.second);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:186:5 ctxCallC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__call(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__call(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

void ctrl_1__call() {
  p('fixture.dart:199:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Pairctrl_1__generic {
  final int first;
  final int second;
  const Pairctrl_1__generic(this.first, this.second);
}

void ctrl_1__generic() {
  p('fixture.dart:212:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:219:5 ctxGenC');
  final int ctxSrc = ctxP;
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__generic(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__generic(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

class Pairctrl_1__closure {
  final int first;
  final int second;
  const Pairctrl_1__closure(this.first, this.second);
}

void ctrl_1__closure() {
  p('fixture.dart:239:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:242:17 func-lit');
    var ctxRes = 0;
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__closure(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__closure(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Pairctrl_1__iface {
  final int first;
  final int second;
  const Pairctrl_1__iface(this.first, this.second);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:269:7 CtxImplC.run');
    var ctxRes = 0;
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__iface(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__iface(second: var v)) {
      ctxRes = v;
    }
    return ctxRes;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:283:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Pairctrl_1__field {
  final int first;
  final int second;
  const Pairctrl_1__field(this.first, this.second);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:300:8 CtxBoxC.run');
    var ctxRes = 0;
    final a = 10;
    final b = 20;
    final pr = Pairctrl_1__field(a, b);
    final u = ctxSrc;
    if (pr case Pairctrl_1__field(second: var v)) {
      ctxRes = v;
    }
    this.f = ctxRes;
  }
}

void ctrl_1__field() {
  p('fixture.dart:314:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Pairctrl_1__elem {
  final int first;
  final int second;
  const Pairctrl_1__elem(this.first, this.second);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:329:11 ctxElemC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__elem(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__elem(second: var v)) {
    ctxRes = v;
  }
  return <int>[ctxRes];
}

void ctrl_1__elem() {
  p('fixture.dart:342:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second__call': flow_patfield_second__call, 'flow_patfield_second__generic': flow_patfield_second__generic, 'flow_patfield_second__closure': flow_patfield_second__closure, 'flow_patfield_second__iface': flow_patfield_second__iface, 'flow_patfield_second__field': flow_patfield_second__field, 'flow_patfield_second__elem': flow_patfield_second__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
