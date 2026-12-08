import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__call {
  final int _v;
  Gxflow_getter_field__call(this._v);
  int get v {
    p('fixture.dart:13:11 Gxflow_getter_field__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:17:11 Gxflow_getter_field__call.w');
    return _v + _v;
  }
}

int ctxCallE(int ctxSrc) {
  p('fixture.dart:23:5 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call(a).v;
  final y = Gxflow_getter_field__call(b).w;
  return x + y;
}

void flow_getter_field__call() {
  p('fixture.dart:33:6 flow_getter_field__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

class Gxflow_getter_field__generic {
  final int _v;
  Gxflow_getter_field__generic(this._v);
  int get v {
    p('fixture.dart:43:11 Gxflow_getter_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:47:11 Gxflow_getter_field__generic.w');
    return _v + _v;
  }
}

void flow_getter_field__generic() {
  p('fixture.dart:53:6 flow_getter_field__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:60:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic(a).v;
  final y = Gxflow_getter_field__generic(b).w;
  return x + y;
}

class Gxflow_getter_field__closure {
  final int _v;
  Gxflow_getter_field__closure(this._v);
  int get v {
    p('fixture.dart:74:11 Gxflow_getter_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:78:11 Gxflow_getter_field__closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure() {
  p('fixture.dart:84:6 flow_getter_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:87:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure(a).v;
    final y = Gxflow_getter_field__closure(b).w;
    return x + y;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxflow_getter_field__iface {
  final int _v;
  Gxflow_getter_field__iface(this._v);
  int get v {
    p('fixture.dart:103:11 Gxflow_getter_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:107:11 Gxflow_getter_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:118:7 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface(a).v;
    final y = Gxflow_getter_field__iface(b).w;
    return x + y;
  }
}

void flow_getter_field__iface() {
  p('fixture.dart:129:6 flow_getter_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxflow_getter_field__field {
  final int _v;
  Gxflow_getter_field__field(this._v);
  int get v {
    p('fixture.dart:140:11 Gxflow_getter_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:144:11 Gxflow_getter_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:153:8 CtxBoxE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__field(a).v;
    final y = Gxflow_getter_field__field(b).w;
    this.f = x + y;
  }
}

void flow_getter_field__field() {
  p('fixture.dart:164:6 flow_getter_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxflow_getter_field__elem {
  final int _v;
  Gxflow_getter_field__elem(this._v);
  int get v {
    p('fixture.dart:176:11 Gxflow_getter_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:180:11 Gxflow_getter_field__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:186:11 ctxElemE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__elem(a).v;
  final y = Gxflow_getter_field__elem(b).w;
  return <int>[x + y];
}

void flow_getter_field__elem() {
  p('fixture.dart:196:6 flow_getter_field__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:207:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:211:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:217:5 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call(a).v;
  final y = Gxctrl_1__call(b).w;
  return x + y;
}

void ctrl_1__call() {
  p('fixture.dart:227:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:237:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:241:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:247:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:254:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic(a).v;
  final y = Gxctrl_1__generic(b).w;
  return x + y;
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:268:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:272:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:278:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:281:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure(a).v;
    final y = Gxctrl_1__closure(b).w;
    return x + y;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:297:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:301:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:312:7 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface(a).v;
    final y = Gxctrl_1__iface(b).w;
    return x + y;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:323:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:334:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:338:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:347:8 CtxBoxC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__field(a).v;
    final y = Gxctrl_1__field(b).w;
    this.f = x + y;
  }
}

void ctrl_1__field() {
  p('fixture.dart:358:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

class Gxctrl_1__elem {
  final int _v;
  Gxctrl_1__elem(this._v);
  int get v {
    p('fixture.dart:370:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:374:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:380:11 ctxElemC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__elem(a).v;
  final y = Gxctrl_1__elem(b).w;
  return <int>[x + y];
}

void ctrl_1__elem() {
  p('fixture.dart:390:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call': flow_getter_field__call, 'flow_getter_field__generic': flow_getter_field__generic, 'flow_getter_field__closure': flow_getter_field__closure, 'flow_getter_field__iface': flow_getter_field__iface, 'flow_getter_field__field': flow_getter_field__field, 'flow_getter_field__elem': flow_getter_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
