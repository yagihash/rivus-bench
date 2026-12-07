import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:13:6 ctxCallE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:18:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__call() {
  p('fixture.dart:26:6 flow_localfn_capture__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_localfn_capture__generic() {
  p('fixture.dart:32:6 flow_localfn_capture__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:44:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__file() {
  p('fixture.dart:52:6 flow_localfn_capture__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_localfn_capture__pkg() {
  p('fixture.dart:58:6 flow_localfn_capture__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_localfn_capture__closure() {
  p('fixture.dart:64:6 flow_localfn_capture__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:72:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:87:8 CtxImplE.run');
    final a = ctxSrc;
    final b = 20;
    final u = 30;
    int pick(int v) {
      p('fixture.dart:92:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

void flow_localfn_capture__iface() {
  p('fixture.dart:101:6 flow_localfn_capture__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_localfn_capture__field() {
  p('fixture.dart:112:6 flow_localfn_capture__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:121:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void flow_localfn_capture__elem() {
  p('fixture.dart:129:6 flow_localfn_capture__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('fixture.dart:137:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:145:6 ctxCallC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:150:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__call() {
  p('fixture.dart:158:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:164:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:170:6 ctxGenC');
  final int ctxSrc = ctxP;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:176:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__file() {
  p('fixture.dart:184:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:190:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:196:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:199:17 func-lit');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:204:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:219:8 CtxImplC.run');
    final a = 10;
    final b = 20;
    final u = ctxSrc;
    int pick(int v) {
      p('fixture.dart:224:9 pick');
      return d() ? v : a;
    }
    final r = pick(b);
    sink(r);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:233:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:244:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:253:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctrl_1__elem() {
  p('fixture.dart:261:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('fixture.dart:269:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_localfn_capture__call': flow_localfn_capture__call, 'flow_localfn_capture__generic': flow_localfn_capture__generic, 'flow_localfn_capture__file': flow_localfn_capture__file, 'flow_localfn_capture__pkg': flow_localfn_capture__pkg, 'flow_localfn_capture__closure': flow_localfn_capture__closure, 'flow_localfn_capture__iface': flow_localfn_capture__iface, 'flow_localfn_capture__field': flow_localfn_capture__field, 'flow_localfn_capture__elem': flow_localfn_capture__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
