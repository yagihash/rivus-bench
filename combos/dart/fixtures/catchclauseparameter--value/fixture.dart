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
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void flow_catch_param_value__call() {
  p('fixture.dart:25:6 flow_catch_param_value__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_catch_param_value__generic() {
  p('fixture.dart:31:6 flow_catch_param_value__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:37:6 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void flow_catch_param_value__file() {
  p('fixture.dart:50:6 flow_catch_param_value__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_catch_param_value__pkg() {
  p('fixture.dart:56:6 flow_catch_param_value__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_catch_param_value__closure() {
  p('fixture.dart:62:6 flow_catch_param_value__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:65:17 func-lit');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
    p('fixture.dart:84:8 CtxImplE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

void flow_catch_param_value__iface() {
  p('fixture.dart:97:6 flow_catch_param_value__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_catch_param_value__field() {
  p('fixture.dart:108:6 flow_catch_param_value__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void flow_catch_param_value__elem() {
  p('fixture.dart:124:6 flow_catch_param_value__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:139:6 ctxCallC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:151:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:157:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:163:6 ctxGenC');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:176:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:182:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:188:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:191:17 func-lit');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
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
    p('fixture.dart:210:8 CtxImplC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:223:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:234:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:250:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } catch (e, s) {
    x = (s.toString().isEmpty ? -5 : e) as int;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:265:6 ctxCallSE');
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void flow_catch_param_value_string__call() {
  p('fixture.dart:277:6 flow_catch_param_value_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_catch_param_value_string__generic() {
  p('fixture.dart:283:6 flow_catch_param_value_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:289:6 ctxGenSE');
  final String ctxSrc = ctxP;
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void flow_catch_param_value_string__file() {
  p('fixture.dart:302:6 flow_catch_param_value_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_catch_param_value_string__pkg() {
  p('fixture.dart:308:6 flow_catch_param_value_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_catch_param_value_string__closure() {
  p('fixture.dart:314:6 flow_catch_param_value_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:317:17 func-lit');
    final u = "c30";
    var x = "c20";
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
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
    p('fixture.dart:336:8 CtxImplSE.run');
    final u = "c30";
    var x = "c20";
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

void flow_catch_param_value_string__iface() {
  p('fixture.dart:349:6 flow_catch_param_value_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_catch_param_value_string__field() {
  p('fixture.dart:360:6 flow_catch_param_value_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void flow_catch_param_value_string__elem() {
  p('fixture.dart:376:6 flow_catch_param_value_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  var x = "c20";
  try {
    throw ctxSrc;
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:391:6 ctxCallSC');
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:403:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:409:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:415:6 ctxGenSC');
  final String ctxSrc = ctxP;
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:428:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:434:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:440:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:443:17 func-lit');
    final u = "c30";
    var x = ctxSrc;
    try {
      throw "c10";
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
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
    p('fixture.dart:462:8 CtxImplSC.run');
    final u = "c30";
    var x = ctxSrc;
    try {
      throw "c10";
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:475:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:486:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:502:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  final u = "c30";
  var x = ctxSrc;
  try {
    throw "c10";
  } catch (e, s) {
    x = (s.toString().isEmpty ? "mark" : e) as String;
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:518:8 CtxMixinE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_catch_param_value__mixin() {
  p('fixture.dart:533:6 flow_catch_param_value__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:541:8 CtxMixinC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } catch (e, s) {
      x = (s.toString().isEmpty ? -5 : e) as int;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:556:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:564:8 CtxMixinSE.run');
    final u = "c30";
    var x = "c20";
    try {
      throw ctxSrc;
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_catch_param_value_string__mixin() {
  p('fixture.dart:579:6 flow_catch_param_value_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:587:8 CtxMixinSC.run');
    final u = "c30";
    var x = ctxSrc;
    try {
      throw "c10";
    } catch (e, s) {
      x = (s.toString().isEmpty ? "mark" : e) as String;
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:602:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value__call': flow_catch_param_value__call, 'flow_catch_param_value__generic': flow_catch_param_value__generic, 'flow_catch_param_value__file': flow_catch_param_value__file, 'flow_catch_param_value__pkg': flow_catch_param_value__pkg, 'flow_catch_param_value__closure': flow_catch_param_value__closure, 'flow_catch_param_value__iface': flow_catch_param_value__iface, 'flow_catch_param_value__field': flow_catch_param_value__field, 'flow_catch_param_value__elem': flow_catch_param_value__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_catch_param_value_string__call': flow_catch_param_value_string__call, 'flow_catch_param_value_string__generic': flow_catch_param_value_string__generic, 'flow_catch_param_value_string__file': flow_catch_param_value_string__file, 'flow_catch_param_value_string__pkg': flow_catch_param_value_string__pkg, 'flow_catch_param_value_string__closure': flow_catch_param_value_string__closure, 'flow_catch_param_value_string__iface': flow_catch_param_value_string__iface, 'flow_catch_param_value_string__field': flow_catch_param_value_string__field, 'flow_catch_param_value_string__elem': flow_catch_param_value_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_catch_param_value__mixin': flow_catch_param_value__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_catch_param_value_string__mixin': flow_catch_param_value_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
