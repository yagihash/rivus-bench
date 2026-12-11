import 'package:rivus_bench_rt/rt.dart';
import 'carrier/carrier.dart' as carrier;

part 'carrier.part.dart';

void fixture() {
  p('fixture.dart:6:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:13:5 ctxCallE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__call() {
  p('fixture.dart:26:6 flow_thrown_param__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__generic() {
  p('fixture.dart:33:6 flow_thrown_param__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__file() {
  p('fixture.dart:54:6 flow_thrown_param__file');
  final ctxS = source();
  final ctxR = ctxFileE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__pkg() {
  p('fixture.dart:61:6 flow_thrown_param__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__closure() {
  p('fixture.dart:68:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerE {
  int run(int src);
}

class CtxImplE implements CtxRunnerE {
  int run(int ctxSrc) {
    p('fixture.dart:92:7 CtxImplE.run');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:106:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:117:8 CtxBoxE.run');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void flow_thrown_param__field() {
  p('fixture.dart:131:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:140:11 ctxElemE');
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void flow_thrown_param__elem() {
  p('fixture.dart:153:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:161:5 ctxCallC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:174:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:181:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:188:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__file() {
  p('fixture.dart:202:6 ctrl_1__file');
  final ctxS = source();
  final ctxR = ctxFileC(ctxS);
  sink(ctxR);
}

void ctrl_1__pkg() {
  p('fixture.dart:209:6 ctrl_1__pkg');
  final ctxS = source();
  final ctxR = carrier.ctxPkgC(ctxS);
  sink(ctxR);
}

void ctrl_1__closure() {
  p('fixture.dart:216:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:219:17 func-lit');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    return x;
  };
  final ctxR = ctxCl();
  sink(ctxR);
}

abstract class CtxRunnerC {
  int run(int src);
}

class CtxImplC implements CtxRunnerC {
  int run(int ctxSrc) {
    p('fixture.dart:240:7 CtxImplC.run');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:254:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:265:8 CtxBoxC.run');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:279:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:288:11 ctxElemC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:301:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

mixin CtxMixinE {
  int run(int ctxSrc) {
    p('fixture.dart:310:7 CtxMixinE.run');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostE with CtxMixinE {}

void flow_thrown_param__mixin() {
  p('fixture.dart:326:6 flow_thrown_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

mixin CtxMixinC {
  int run(int ctxSrc) {
    p('fixture.dart:335:7 CtxMixinC.run');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:351:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  final ctxV = ctxH.run(ctxS);
  sink(ctxV);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__file': flow_thrown_param__file, 'flow_thrown_param__pkg': flow_thrown_param__pkg, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_thrown_param__mixin': flow_thrown_param__mixin, 'ctrl_1__mixin': ctrl_1__mixin};
