import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Eoflow_extension_override_getter__call {
  int v = 0;
}

extension EoExtflow_extension_override_getter__call on Eoflow_extension_override_getter__call {
  int get peek {
    p('fixture.dart:18:11 EoExtflow_extension_override_getter__call.peek');
    return v;
  }
}

void ctxCallE(int ctxSrc) {
  p('fixture.dart:24:6 ctxCallE');
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__call();
  b.v = a;
  final r = EoExtflow_extension_override_getter__call(b).peek;
  sink(r);
}

void flow_extension_override_getter__call() {
  p('fixture.dart:34:6 flow_extension_override_getter__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

class Eoflow_extension_override_getter__generic {
  int v = 0;
}

extension EoExtflow_extension_override_getter__generic on Eoflow_extension_override_getter__generic {
  int get peek {
    p('fixture.dart:45:11 EoExtflow_extension_override_getter__generic.peek');
    return v;
  }
}

void flow_extension_override_getter__generic() {
  p('fixture.dart:51:6 flow_extension_override_getter__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:57:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__generic();
  b.v = a;
  final r = EoExtflow_extension_override_getter__generic(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter__file {
  int v = 0;
}

extension EoExtflow_extension_override_getter__file on Eoflow_extension_override_getter__file {
  int get peek {
    p('fixture.dart:73:11 EoExtflow_extension_override_getter__file.peek');
    return v;
  }
}

void flow_extension_override_getter__file() {
  p('fixture.dart:79:6 flow_extension_override_getter__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_extension_override_getter__pkg() {
  p('fixture.dart:85:6 flow_extension_override_getter__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

class Eoflow_extension_override_getter__closure {
  int v = 0;
}

extension EoExtflow_extension_override_getter__closure on Eoflow_extension_override_getter__closure {
  int get peek {
    p('fixture.dart:96:11 EoExtflow_extension_override_getter__closure.peek');
    return v;
  }
}

void flow_extension_override_getter__closure() {
  p('fixture.dart:102:6 flow_extension_override_getter__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:105:17 func-lit');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__closure();
    b.v = a;
    final r = EoExtflow_extension_override_getter__closure(b).peek;
    sink(r);
  };
  ctxCl();
}

class Eoflow_extension_override_getter__iface {
  int v = 0;
}

extension EoExtflow_extension_override_getter__iface on Eoflow_extension_override_getter__iface {
  int get peek {
    p('fixture.dart:122:11 EoExtflow_extension_override_getter__iface.peek');
    return v;
  }
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:133:8 CtxImplE.run');
    final a = ctxSrc;
    final u = 20;
    final b = Eoflow_extension_override_getter__iface();
    b.v = a;
    final r = EoExtflow_extension_override_getter__iface(b).peek;
    sink(r);
  }
}

void flow_extension_override_getter__iface() {
  p('fixture.dart:144:6 flow_extension_override_getter__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class Eoflow_extension_override_getter__field {
  int v = 0;
}

extension EoExtflow_extension_override_getter__field on Eoflow_extension_override_getter__field {
  int get peek {
    p('fixture.dart:156:11 EoExtflow_extension_override_getter__field.peek');
    return v;
  }
}

class CtxBoxE {
  int f = 0;
}

void flow_extension_override_getter__field() {
  p('fixture.dart:166:6 flow_extension_override_getter__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__field();
  b.v = a;
  final r = EoExtflow_extension_override_getter__field(b).peek;
  sink(r);
}

class Eoflow_extension_override_getter__elem {
  int v = 0;
}

extension EoExtflow_extension_override_getter__elem on Eoflow_extension_override_getter__elem {
  int get peek {
    p('fixture.dart:185:11 EoExtflow_extension_override_getter__elem.peek');
    return v;
  }
}

void flow_extension_override_getter__elem() {
  p('fixture.dart:191:6 flow_extension_override_getter__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final u = 20;
  final b = Eoflow_extension_override_getter__elem();
  b.v = a;
  final r = EoExtflow_extension_override_getter__elem(b).peek;
  sink(r);
}

class Eoctrl_1__call {
  int v = 0;
}

extension EoExtctrl_1__call on Eoctrl_1__call {
  int get peek {
    p('fixture.dart:209:11 EoExtctrl_1__call.peek');
    return v;
  }
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:215:6 ctxCallC');
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__call();
  b.v = a;
  final r = EoExtctrl_1__call(b).peek;
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:225:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

class Eoctrl_1__generic {
  int v = 0;
}

extension EoExtctrl_1__generic on Eoctrl_1__generic {
  int get peek {
    p('fixture.dart:236:11 EoExtctrl_1__generic.peek');
    return v;
  }
}

void ctrl_1__generic() {
  p('fixture.dart:242:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:248:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__generic();
  b.v = a;
  final r = EoExtctrl_1__generic(b).peek;
  sink(r);
}

class Eoctrl_1__file {
  int v = 0;
}

extension EoExtctrl_1__file on Eoctrl_1__file {
  int get peek {
    p('fixture.dart:264:11 EoExtctrl_1__file.peek');
    return v;
  }
}

void ctrl_1__file() {
  p('fixture.dart:270:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:276:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

class Eoctrl_1__closure {
  int v = 0;
}

extension EoExtctrl_1__closure on Eoctrl_1__closure {
  int get peek {
    p('fixture.dart:287:11 EoExtctrl_1__closure.peek');
    return v;
  }
}

void ctrl_1__closure() {
  p('fixture.dart:293:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:296:17 func-lit');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__closure();
    b.v = a;
    final r = EoExtctrl_1__closure(b).peek;
    sink(r);
  };
  ctxCl();
}

class Eoctrl_1__iface {
  int v = 0;
}

extension EoExtctrl_1__iface on Eoctrl_1__iface {
  int get peek {
    p('fixture.dart:313:11 EoExtctrl_1__iface.peek');
    return v;
  }
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:324:8 CtxImplC.run');
    final a = 10;
    final u = ctxSrc;
    final b = Eoctrl_1__iface();
    b.v = a;
    final r = EoExtctrl_1__iface(b).peek;
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:335:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class Eoctrl_1__field {
  int v = 0;
}

extension EoExtctrl_1__field on Eoctrl_1__field {
  int get peek {
    p('fixture.dart:347:11 EoExtctrl_1__field.peek');
    return v;
  }
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:357:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__field();
  b.v = a;
  final r = EoExtctrl_1__field(b).peek;
  sink(r);
}

class Eoctrl_1__elem {
  int v = 0;
}

extension EoExtctrl_1__elem on Eoctrl_1__elem {
  int get peek {
    p('fixture.dart:376:11 EoExtctrl_1__elem.peek');
    return v;
  }
}

void ctrl_1__elem() {
  p('fixture.dart:382:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final u = ctxSrc;
  final b = Eoctrl_1__elem();
  b.v = a;
  final r = EoExtctrl_1__elem(b).peek;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter__call': flow_extension_override_getter__call, 'flow_extension_override_getter__generic': flow_extension_override_getter__generic, 'flow_extension_override_getter__file': flow_extension_override_getter__file, 'flow_extension_override_getter__pkg': flow_extension_override_getter__pkg, 'flow_extension_override_getter__closure': flow_extension_override_getter__closure, 'flow_extension_override_getter__iface': flow_extension_override_getter__iface, 'flow_extension_override_getter__field': flow_extension_override_getter__field, 'flow_extension_override_getter__elem': flow_extension_override_getter__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
