import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Stflow_setter_arg_field__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:12:7 Stflow_setter_arg_field__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:16:11 Stflow_setter_arg_field__call.s');
    return _s;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:22:5 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__call();
  o.s = a;
  final r = o.s;
  return r;
}

void flow_setter_arg_field__call() {
  p('fixture.dart:32:6 flow_setter_arg_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Stflow_setter_arg_field__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:41:7 Stflow_setter_arg_field__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:45:11 Stflow_setter_arg_field__generic.s');
    return _s;
  }
}

void flow_setter_arg_field__generic() {
  p('fixture.dart:51:6 flow_setter_arg_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:58:5 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__generic();
  o.s = a;
  final r = o.s;
  return r;
}

class Stflow_setter_arg_field__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:71:7 Stflow_setter_arg_field__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:75:11 Stflow_setter_arg_field__closure.s');
    return _s;
  }
}

void flow_setter_arg_field__closure() {
  p('fixture.dart:81:6 flow_setter_arg_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:84:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__closure();
    o.s = a;
    final r = o.s;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Stflow_setter_arg_field__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:99:7 Stflow_setter_arg_field__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:103:11 Stflow_setter_arg_field__iface.s');
    return _s;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:114:7 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__iface();
    o.s = a;
    final r = o.s;
    return r;
  }
}

void flow_setter_arg_field__iface() {
  p('fixture.dart:125:6 flow_setter_arg_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Stflow_setter_arg_field__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:135:7 Stflow_setter_arg_field__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:139:11 Stflow_setter_arg_field__field.s');
    return _s;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:148:8 CtxBoxE.run');
    final a = ctxSrc;
    final u = 20;
    final o = Stflow_setter_arg_field__field();
    o.s = a;
    final r = o.s;
    this.f = r;
  }
}

void flow_setter_arg_field__field() {
  p('fixture.dart:159:6 flow_setter_arg_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Stflow_setter_arg_field__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:170:7 Stflow_setter_arg_field__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:174:11 Stflow_setter_arg_field__elem.s');
    return _s;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:180:11 ctxElemE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__elem();
  o.s = a;
  final r = o.s;
  return <int>[r];
}

void flow_setter_arg_field__elem() {
  p('fixture.dart:190:6 flow_setter_arg_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Stctrl_1__call {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:200:7 Stctrl_1__call.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:204:11 Stctrl_1__call.s');
    return _s;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:210:5 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__call();
  o.s = a;
  final r = o.s;
  return r;
}

void ctrl_1__call() {
  p('fixture.dart:220:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Stctrl_1__generic {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:229:7 Stctrl_1__generic.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:233:11 Stctrl_1__generic.s');
    return _s;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:239:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:246:5 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__generic();
  o.s = a;
  final r = o.s;
  return r;
}

class Stctrl_1__closure {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:259:7 Stctrl_1__closure.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:263:11 Stctrl_1__closure.s');
    return _s;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:269:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:272:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__closure();
    o.s = a;
    final r = o.s;
    return r;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Stctrl_1__iface {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:287:7 Stctrl_1__iface.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:291:11 Stctrl_1__iface.s');
    return _s;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:302:7 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__iface();
    o.s = a;
    final r = o.s;
    return r;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:313:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Stctrl_1__field {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:323:7 Stctrl_1__field.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:327:11 Stctrl_1__field.s');
    return _s;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:336:8 CtxBoxC.run');
    final a = 10;
    final u = ctxSrc;
    final o = Stctrl_1__field();
    o.s = a;
    final r = o.s;
    this.f = r;
  }
}

void ctrl_1__field() {
  p('fixture.dart:347:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Stctrl_1__elem {
  int _s = 0;
  set s(int v) {
    p('fixture.dart:358:7 Stctrl_1__elem.s=');
    _s = v;
  }
  int get s {
    p('fixture.dart:362:11 Stctrl_1__elem.s');
    return _s;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:368:11 ctxElemC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__elem();
  o.s = a;
  final r = o.s;
  return <int>[r];
}

void ctrl_1__elem() {
  p('fixture.dart:378:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_setter_arg_field__call': flow_setter_arg_field__call, 'flow_setter_arg_field__generic': flow_setter_arg_field__generic, 'flow_setter_arg_field__closure': flow_setter_arg_field__closure, 'flow_setter_arg_field__iface': flow_setter_arg_field__iface, 'flow_setter_arg_field__field': flow_setter_arg_field__field, 'flow_setter_arg_field__elem': flow_setter_arg_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
