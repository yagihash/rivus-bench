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
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__call() {
  p('fixture.dart:26:6 flow_thrown_param__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_thrown_param__generic() {
  p('fixture.dart:32:6 flow_thrown_param__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:38:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__file() {
  p('fixture.dart:52:6 flow_thrown_param__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_thrown_param__pkg() {
  p('fixture.dart:58:6 flow_thrown_param__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_thrown_param__closure() {
  p('fixture.dart:64:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:67:17 func-lit');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerE {
  void run(int src);
}

class CtxImplE implements CtxRunnerE {
  void run(int ctxSrc) {
    p('fixture.dart:87:8 CtxImplE.run');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:101:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_thrown_param__field() {
  p('fixture.dart:112:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__elem() {
  p('fixture.dart:129:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw ctxSrc);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:145:6 ctxCallC');
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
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
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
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
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerC {
  void run(int src);
}

class CtxImplC implements CtxRunnerC {
  void run(int ctxSrc) {
    p('fixture.dart:219:8 CtxImplC.run');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    sink(x);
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
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:261:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final int? n = d() ? 20 : null;
  int x;
  try {
    x = n ?? (throw 10);
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:277:6 ctxCallSE');
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__call() {
  p('fixture.dart:290:6 flow_thrown_param_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_thrown_param_string__generic() {
  p('fixture.dart:296:6 flow_thrown_param_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:302:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__file() {
  p('fixture.dart:316:6 flow_thrown_param_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_thrown_param_string__pkg() {
  p('fixture.dart:322:6 flow_thrown_param_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_thrown_param_string__closure() {
  p('fixture.dart:328:6 flow_thrown_param_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:331:17 func-lit');
    final u = "c30";
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw ctxSrc);
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSE {
  void run(String src);
}

class CtxImplSE implements CtxRunnerSE {
  void run(String ctxSrc) {
    p('fixture.dart:351:8 CtxImplSE.run');
    final u = "c30";
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw ctxSrc);
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

void flow_thrown_param_string__iface() {
  p('fixture.dart:365:6 flow_thrown_param_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_thrown_param_string__field() {
  p('fixture.dart:376:6 flow_thrown_param_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__elem() {
  p('fixture.dart:393:6 flow_thrown_param_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw ctxSrc);
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:409:6 ctxCallSC');
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:422:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:428:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:434:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:448:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:454:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:460:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:463:17 func-lit');
    final u = ctxSrc;
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw "c10");
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  };
  ctxCl();
}

abstract class CtxRunnerSC {
  void run(String src);
}

class CtxImplSC implements CtxRunnerSC {
  void run(String ctxSrc) {
    p('fixture.dart:483:8 CtxImplSC.run');
    final u = ctxSrc;
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw "c10");
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:497:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:508:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:525:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = ctxSrc;
  final String? n = d() ? "c20" : null;
  String x;
  try {
    x = n ?? (throw "c10");
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:542:8 CtxMixinE.run');
    final u = 30;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw ctxSrc);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_thrown_param__mixin() {
  p('fixture.dart:558:6 flow_thrown_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:566:8 CtxMixinC.run');
    final u = ctxSrc;
    final int? n = d() ? 20 : null;
    int x;
    try {
      x = n ?? (throw 10);
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:582:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:590:8 CtxMixinSE.run');
    final u = "c30";
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw ctxSrc);
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_thrown_param_string__mixin() {
  p('fixture.dart:606:6 flow_thrown_param_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:614:8 CtxMixinSC.run');
    final u = ctxSrc;
    final String? n = d() ? "c20" : null;
    String x;
    try {
      x = n ?? (throw "c10");
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:630:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__file': flow_thrown_param__file, 'flow_thrown_param__pkg': flow_thrown_param__pkg, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_thrown_param_string__call': flow_thrown_param_string__call, 'flow_thrown_param_string__generic': flow_thrown_param_string__generic, 'flow_thrown_param_string__file': flow_thrown_param_string__file, 'flow_thrown_param_string__pkg': flow_thrown_param_string__pkg, 'flow_thrown_param_string__closure': flow_thrown_param_string__closure, 'flow_thrown_param_string__iface': flow_thrown_param_string__iface, 'flow_thrown_param_string__field': flow_thrown_param_string__field, 'flow_thrown_param_string__elem': flow_thrown_param_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_thrown_param__mixin': flow_thrown_param__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_thrown_param_string__mixin': flow_thrown_param_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
