import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rnflow_named_primary_field__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:13:3 Rnflow_named_primary_field__call.make');
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:18:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__call.make(a).x;
  return r;
}

void flow_named_primary_field__call() {
  p('fixture.dart:26:6 flow_named_primary_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Rnflow_named_primary_field__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:36:3 Rnflow_named_primary_field__generic.make');
  }
}

void flow_named_primary_field__generic() {
  p('fixture.dart:41:6 flow_named_primary_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:48:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__generic.make(a).x;
  return r;
}

class Rnflow_named_primary_field__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:60:3 Rnflow_named_primary_field__closure.make');
  }
}

void flow_named_primary_field__closure() {
  p('fixture.dart:65:6 flow_named_primary_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:68:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__closure.make(a).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rnflow_named_primary_field__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:82:3 Rnflow_named_primary_field__iface.make');
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:92:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__iface.make(a).x;
    return r;
  }
}

void flow_named_primary_field__iface() {
  p('fixture.dart:101:6 flow_named_primary_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Rnflow_named_primary_field__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:112:3 Rnflow_named_primary_field__field.make');
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:120:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final r = Rnflow_named_primary_field__field.make(a).x;
    this.f = r;
  }
}

void flow_named_primary_field__field() {
  p('fixture.dart:129:6 flow_named_primary_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Rnflow_named_primary_field__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:141:3 Rnflow_named_primary_field__elem.make');
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:146:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final r = Rnflow_named_primary_field__elem.make(a).x;
  return <int>[r];
}

void flow_named_primary_field__elem() {
  p('fixture.dart:154:6 flow_named_primary_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Rnctrl_1__call.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:165:3 Rnctrl_1__call.make');
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:170:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__call.make(a).x;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:178:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Rnctrl_1__generic.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:188:3 Rnctrl_1__generic.make');
  }
}

void ctrl_1__generic() {
  p('fixture.dart:193:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:200:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__generic.make(a).x;
  return r;
}

class Rnctrl_1__closure.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:212:3 Rnctrl_1__closure.make');
  }
}

void ctrl_1__closure() {
  p('fixture.dart:217:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:220:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__closure.make(a).x;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Rnctrl_1__iface.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:234:3 Rnctrl_1__iface.make');
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:244:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__iface.make(a).x;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:253:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Rnctrl_1__field.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:264:3 Rnctrl_1__field.make');
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:272:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final r = Rnctrl_1__field.make(a).x;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:281:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Rnctrl_1__elem.make(final int x) {
  final int y;

  this : y = x {
    p('fixture.dart:293:3 Rnctrl_1__elem.make');
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:298:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final r = Rnctrl_1__elem.make(a).x;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:306:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_primary_field__call': flow_named_primary_field__call, 'flow_named_primary_field__generic': flow_named_primary_field__generic, 'flow_named_primary_field__closure': flow_named_primary_field__closure, 'flow_named_primary_field__iface': flow_named_primary_field__iface, 'flow_named_primary_field__field': flow_named_primary_field__field, 'flow_named_primary_field__elem': flow_named_primary_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
