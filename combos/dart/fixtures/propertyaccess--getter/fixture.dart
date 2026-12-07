import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Gxflow_getter_field__call {
  final int _v;
  Gxflow_getter_field__call(this._v);
  int get v {
    p('fixture.dart:16:11 Gxflow_getter_field__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:20:11 Gxflow_getter_field__call.w');
    return _v + _v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:26:6 ctxCallE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__call(a).v;
  final y = Gxflow_getter_field__call(b).w;
  sink(x + y);
}

void flow_getter_field__call() {
  p('fixture.dart:36:6 flow_getter_field__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Gxflow_getter_field__generic {
  final int _v;
  Gxflow_getter_field__generic(this._v);
  int get v {
    p('fixture.dart:45:11 Gxflow_getter_field__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:49:11 Gxflow_getter_field__generic.w');
    return _v + _v;
  }
}

void flow_getter_field__generic() {
  p('fixture.dart:55:6 flow_getter_field__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:61:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__generic(a).v;
  final y = Gxflow_getter_field__generic(b).w;
  sink(x + y);
}

class Gxflow_getter_field__file {
  final int _v;
  Gxflow_getter_field__file(this._v);
  int get v {
    p('fixture.dart:75:11 Gxflow_getter_field__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:79:11 Gxflow_getter_field__file.w');
    return _v + _v;
  }
}

void flow_getter_field__file() {
  p('fixture.dart:85:6 flow_getter_field__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_getter_field__pkg() {
  p('fixture.dart:91:6 flow_getter_field__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Gxflow_getter_field__closure {
  final int _v;
  Gxflow_getter_field__closure(this._v);
  int get v {
    p('fixture.dart:100:11 Gxflow_getter_field__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:104:11 Gxflow_getter_field__closure.w');
    return _v + _v;
  }
}

void flow_getter_field__closure() {
  p('fixture.dart:110:6 flow_getter_field__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:113:17 func-lit');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__closure(a).v;
    final y = Gxflow_getter_field__closure(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxflow_getter_field__iface {
  final int _v;
  Gxflow_getter_field__iface(this._v);
  int get v {
    p('fixture.dart:128:11 Gxflow_getter_field__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:132:11 Gxflow_getter_field__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:143:8 CtxImplE.run');
    final u = 30;
    final a = ctxSrc;
    final b = 20;
    final x = Gxflow_getter_field__iface(a).v;
    final y = Gxflow_getter_field__iface(b).w;
    sink(x + y);
  }
}

void flow_getter_field__iface() {
  p('fixture.dart:154:6 flow_getter_field__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Gxflow_getter_field__field {
  final int _v;
  Gxflow_getter_field__field(this._v);
  int get v {
    p('fixture.dart:164:11 Gxflow_getter_field__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:168:11 Gxflow_getter_field__field.w');
    return _v + _v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_getter_field__field() {
  p('fixture.dart:178:6 flow_getter_field__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__field(a).v;
  final y = Gxflow_getter_field__field(b).w;
  sink(x + y);
}

class Gxflow_getter_field__elem {
  final int _v;
  Gxflow_getter_field__elem(this._v);
  int get v {
    p('fixture.dart:195:11 Gxflow_getter_field__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:199:11 Gxflow_getter_field__elem.w');
    return _v + _v;
  }
}

void flow_getter_field__elem() {
  p('fixture.dart:205:6 flow_getter_field__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__elem(a).v;
  final y = Gxflow_getter_field__elem(b).w;
  sink(x + y);
}

class Gxctrl_1__call {
  final int _v;
  Gxctrl_1__call(this._v);
  int get v {
    p('fixture.dart:221:11 Gxctrl_1__call.v');
    return _v;
  }
  int get w {
    p('fixture.dart:225:11 Gxctrl_1__call.w');
    return _v + _v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:231:6 ctxCallC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__call(a).v;
  final y = Gxctrl_1__call(b).w;
  sink(x + y);
}

void ctrl_1__call() {
  p('fixture.dart:241:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Gxctrl_1__generic {
  final int _v;
  Gxctrl_1__generic(this._v);
  int get v {
    p('fixture.dart:250:11 Gxctrl_1__generic.v');
    return _v;
  }
  int get w {
    p('fixture.dart:254:11 Gxctrl_1__generic.w');
    return _v + _v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:260:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:266:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__generic(a).v;
  final y = Gxctrl_1__generic(b).w;
  sink(x + y);
}

class Gxctrl_1__file {
  final int _v;
  Gxctrl_1__file(this._v);
  int get v {
    p('fixture.dart:280:11 Gxctrl_1__file.v');
    return _v;
  }
  int get w {
    p('fixture.dart:284:11 Gxctrl_1__file.w');
    return _v + _v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:290:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:296:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Gxctrl_1__closure {
  final int _v;
  Gxctrl_1__closure(this._v);
  int get v {
    p('fixture.dart:305:11 Gxctrl_1__closure.v');
    return _v;
  }
  int get w {
    p('fixture.dart:309:11 Gxctrl_1__closure.w');
    return _v + _v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:315:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:318:17 func-lit');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__closure(a).v;
    final y = Gxctrl_1__closure(b).w;
    sink(x + y);
  };
  ctxCl();
}

class Gxctrl_1__iface {
  final int _v;
  Gxctrl_1__iface(this._v);
  int get v {
    p('fixture.dart:333:11 Gxctrl_1__iface.v');
    return _v;
  }
  int get w {
    p('fixture.dart:337:11 Gxctrl_1__iface.w');
    return _v + _v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:348:8 CtxImplC.run');
    final u = ctxSrc;
    final a = 10;
    final b = 20;
    final x = Gxctrl_1__iface(a).v;
    final y = Gxctrl_1__iface(b).w;
    sink(x + y);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:359:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Gxctrl_1__field {
  final int _v;
  Gxctrl_1__field(this._v);
  int get v {
    p('fixture.dart:369:11 Gxctrl_1__field.v');
    return _v;
  }
  int get w {
    p('fixture.dart:373:11 Gxctrl_1__field.w');
    return _v + _v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:383:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__field(a).v;
  final y = Gxctrl_1__field(b).w;
  sink(x + y);
}

class Gxctrl_1__elem {
  final int _v;
  Gxctrl_1__elem(this._v);
  int get v {
    p('fixture.dart:400:11 Gxctrl_1__elem.v');
    return _v;
  }
  int get w {
    p('fixture.dart:404:11 Gxctrl_1__elem.w');
    return _v + _v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:410:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__elem(a).v;
  final y = Gxctrl_1__elem(b).w;
  sink(x + y);
}

final Map<String, dynamic Function()> flowVariants = {'flow_getter_field__call': flow_getter_field__call, 'flow_getter_field__generic': flow_getter_field__generic, 'flow_getter_field__file': flow_getter_field__file, 'flow_getter_field__pkg': flow_getter_field__pkg, 'flow_getter_field__closure': flow_getter_field__closure, 'flow_getter_field__iface': flow_getter_field__iface, 'flow_getter_field__field': flow_getter_field__field, 'flow_getter_field__elem': flow_getter_field__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
