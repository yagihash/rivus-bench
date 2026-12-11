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
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__call() {
  p('fixture.dart:28:6 flow_thrown_param__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_thrown_param__generic() {
  p('fixture.dart:34:6 flow_thrown_param__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:40:6 ctxGenE');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__file() {
  p('fixture.dart:56:6 flow_thrown_param__file');
  final ctxS = source();
  ctxFileE(ctxS);
}

void flow_thrown_param__pkg() {
  p('fixture.dart:62:6 flow_thrown_param__pkg');
  final ctxS = source();
  carrier.ctxPkgE(ctxS);
}

void flow_thrown_param__closure() {
  p('fixture.dart:68:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:71:17 func-lit');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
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
    p('fixture.dart:93:8 CtxImplE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:109:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_thrown_param__field() {
  p('fixture.dart:120:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param__elem() {
  p('fixture.dart:139:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxCallI(int ctxSrc) {
  p('fixture.dart:157:6 ctxCallI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_cond__call() {
  p('fixture.dart:172:6 flow_thrown_cond__call');
  final ctxS = source();
  ctxCallI(ctxS);
}

void flow_thrown_cond__generic() {
  p('fixture.dart:178:6 flow_thrown_cond__generic');
  final ctxS = source();
  ctxGenI(ctxS);
}

void ctxGenI<T extends int>(T ctxP) {
  p('fixture.dart:184:6 ctxGenI');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_cond__file() {
  p('fixture.dart:200:6 flow_thrown_cond__file');
  final ctxS = source();
  ctxFileI(ctxS);
}

void flow_thrown_cond__pkg() {
  p('fixture.dart:206:6 flow_thrown_cond__pkg');
  final ctxS = source();
  carrier.ctxPkgI(ctxS);
}

void flow_thrown_cond__closure() {
  p('fixture.dart:212:6 flow_thrown_cond__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:215:17 func-lit');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  };
  ctxCl();
}

abstract class CtxRunnerI {
  void run(int src);
}

class CtxImplI implements CtxRunnerI {
  void run(int ctxSrc) {
    p('fixture.dart:237:8 CtxImplI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

void flow_thrown_cond__iface() {
  p('fixture.dart:253:6 flow_thrown_cond__iface');
  final ctxS = source();
  final CtxRunnerI ctxR = CtxImplI();
  ctxR.run(ctxS);
}

class CtxBoxI {
  int f = 0;
}

void flow_thrown_cond__field() {
  p('fixture.dart:264:6 flow_thrown_cond__field');
  final ctxS = source();
  final ctxB = CtxBoxI();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_cond__elem() {
  p('fixture.dart:283:6 flow_thrown_cond__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxCallC(int ctxSrc) {
  p('fixture.dart:301:6 ctxCallC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1__call() {
  p('fixture.dart:316:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:322:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:328:6 ctxGenC');
  final int ctxSrc = ctxP;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1__file() {
  p('fixture.dart:344:6 ctrl_1__file');
  final ctxS = source();
  ctxFileC(ctxS);
}

void ctrl_1__pkg() {
  p('fixture.dart:350:6 ctrl_1__pkg');
  final ctxS = source();
  carrier.ctxPkgC(ctxS);
}

void ctrl_1__closure() {
  p('fixture.dart:356:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:359:17 func-lit');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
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
    p('fixture.dart:381:8 CtxImplC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

void ctrl_1__iface() {
  p('fixture.dart:397:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:408:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1__elem() {
  p('fixture.dart:427:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = <int>[ctxS];
  final ctxSrc = ctxE[0];
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctxCallSE(String ctxSrc) {
  p('fixture.dart:445:6 ctxCallSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__call() {
  p('fixture.dart:460:6 flow_thrown_param_string__call');
  final ctxS = sourceString();
  ctxCallSE(ctxS);
}

void flow_thrown_param_string__generic() {
  p('fixture.dart:466:6 flow_thrown_param_string__generic');
  final ctxS = sourceString();
  ctxGenSE(ctxS);
}

void ctxGenSE<T extends String>(T ctxP) {
  p('fixture.dart:472:6 ctxGenSE');
  final String ctxSrc = ctxP;
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__file() {
  p('fixture.dart:488:6 flow_thrown_param_string__file');
  final ctxS = sourceString();
  ctxFileSE(ctxS);
}

void flow_thrown_param_string__pkg() {
  p('fixture.dart:494:6 flow_thrown_param_string__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSE(ctxS);
}

void flow_thrown_param_string__closure() {
  p('fixture.dart:500:6 flow_thrown_param_string__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:503:17 func-lit');
    var x = "c10";
    final c = 30;
    final u = "c40";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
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
    p('fixture.dart:525:8 CtxImplSE.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

void flow_thrown_param_string__iface() {
  p('fixture.dart:541:6 flow_thrown_param_string__iface');
  final ctxS = sourceString();
  final CtxRunnerSE ctxR = CtxImplSE();
  ctxR.run(ctxS);
}

class CtxBoxSE {
  String f = "";
}

void flow_thrown_param_string__field() {
  p('fixture.dart:552:6 flow_thrown_param_string__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSE();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_param_string__elem() {
  p('fixture.dart:571:6 flow_thrown_param_string__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw ctxSrc;
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctxCallSC(String ctxSrc) {
  p('fixture.dart:589:6 ctxCallSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__call() {
  p('fixture.dart:604:6 ctrl_2__call');
  final ctxS = sourceString();
  ctxCallSC(ctxS);
}

void ctrl_2__generic() {
  p('fixture.dart:610:6 ctrl_2__generic');
  final ctxS = sourceString();
  ctxGenSC(ctxS);
}

void ctxGenSC<T extends String>(T ctxP) {
  p('fixture.dart:616:6 ctxGenSC');
  final String ctxSrc = ctxP;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__file() {
  p('fixture.dart:632:6 ctrl_2__file');
  final ctxS = sourceString();
  ctxFileSC(ctxS);
}

void ctrl_2__pkg() {
  p('fixture.dart:638:6 ctrl_2__pkg');
  final ctxS = sourceString();
  carrier.ctxPkgSC(ctxS);
}

void ctrl_2__closure() {
  p('fixture.dart:644:6 ctrl_2__closure');
  final ctxSrc = sourceString();
  final ctxCl = () {
    p('fixture.dart:647:17 func-lit');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c20";
      }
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
    p('fixture.dart:669:8 CtxImplSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c20";
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

void ctrl_2__iface() {
  p('fixture.dart:685:6 ctrl_2__iface');
  final ctxS = sourceString();
  final CtxRunnerSC ctxR = CtxImplSC();
  ctxR.run(ctxS);
}

class CtxBoxSC {
  String f = "";
}

void ctrl_2__field() {
  p('fixture.dart:696:6 ctrl_2__field');
  final ctxS = sourceString();
  final ctxB = CtxBoxSC();
  ctxB.f = ctxS;
  final ctxSrc = ctxB.f;
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_2__elem() {
  p('fixture.dart:715:6 ctrl_2__elem');
  final ctxS = sourceString();
  final ctxE = <String>[ctxS];
  final ctxSrc = ctxE[0];
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

mixin CtxMixinE {
  void run(int ctxSrc) {
    p('fixture.dart:734:8 CtxMixinE.run');
    var x = 10;
    final c = 30;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

class CtxHostE with CtxMixinE {}

void flow_thrown_param__mixin() {
  p('fixture.dart:752:6 flow_thrown_param__mixin');
  final ctxS = source();
  final ctxH = CtxHostE();
  ctxH.run(ctxS);
}

mixin CtxMixinI {
  void run(int ctxSrc) {
    p('fixture.dart:760:8 CtxMixinI.run');
    var x = 10;
    final c = ctxSrc;
    final u = 40;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

class CtxHostI with CtxMixinI {}

void flow_thrown_cond__mixin() {
  p('fixture.dart:778:6 flow_thrown_cond__mixin');
  final ctxS = source();
  final ctxH = CtxHostI();
  ctxH.run(ctxS);
}

mixin CtxMixinC {
  void run(int ctxSrc) {
    p('fixture.dart:786:8 CtxMixinC.run');
    var x = 10;
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw 20;
      }
    } on int catch (e) {
      x = e;
    }
    sink(x);
  }
}

class CtxHostC with CtxMixinC {}

void ctrl_1__mixin() {
  p('fixture.dart:804:6 ctrl_1__mixin');
  final ctxS = source();
  final ctxH = CtxHostC();
  ctxH.run(ctxS);
}

mixin CtxMixinSE {
  void run(String ctxSrc) {
    p('fixture.dart:812:8 CtxMixinSE.run');
    var x = "c10";
    final c = 30;
    final u = "c40";
    try {
      if (c >= 0 && d()) {
        throw ctxSrc;
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

class CtxHostSE with CtxMixinSE {}

void flow_thrown_param_string__mixin() {
  p('fixture.dart:830:6 flow_thrown_param_string__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSE();
  ctxH.run(ctxS);
}

mixin CtxMixinSC {
  void run(String ctxSrc) {
    p('fixture.dart:838:8 CtxMixinSC.run');
    var x = "c10";
    final c = 30;
    final u = ctxSrc;
    try {
      if (c >= 0 && d()) {
        throw "c20";
      }
    } on String catch (e) {
      x = e;
    }
    sinkString(x);
  }
}

class CtxHostSC with CtxMixinSC {}

void ctrl_2__mixin() {
  p('fixture.dart:856:6 ctrl_2__mixin');
  final ctxS = sourceString();
  final ctxH = CtxHostSC();
  ctxH.run(ctxS);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__file': flow_thrown_param__file, 'flow_thrown_param__pkg': flow_thrown_param__pkg, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'flow_thrown_cond__call': flow_thrown_cond__call, 'flow_thrown_cond__generic': flow_thrown_cond__generic, 'flow_thrown_cond__file': flow_thrown_cond__file, 'flow_thrown_cond__pkg': flow_thrown_cond__pkg, 'flow_thrown_cond__closure': flow_thrown_cond__closure, 'flow_thrown_cond__iface': flow_thrown_cond__iface, 'flow_thrown_cond__field': flow_thrown_cond__field, 'flow_thrown_cond__elem': flow_thrown_cond__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__file': ctrl_1__file, 'ctrl_1__pkg': ctrl_1__pkg, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem, 'flow_thrown_param_string__call': flow_thrown_param_string__call, 'flow_thrown_param_string__generic': flow_thrown_param_string__generic, 'flow_thrown_param_string__file': flow_thrown_param_string__file, 'flow_thrown_param_string__pkg': flow_thrown_param_string__pkg, 'flow_thrown_param_string__closure': flow_thrown_param_string__closure, 'flow_thrown_param_string__iface': flow_thrown_param_string__iface, 'flow_thrown_param_string__field': flow_thrown_param_string__field, 'flow_thrown_param_string__elem': flow_thrown_param_string__elem, 'ctrl_2__call': ctrl_2__call, 'ctrl_2__generic': ctrl_2__generic, 'ctrl_2__file': ctrl_2__file, 'ctrl_2__pkg': ctrl_2__pkg, 'ctrl_2__closure': ctrl_2__closure, 'ctrl_2__iface': ctrl_2__iface, 'ctrl_2__field': ctrl_2__field, 'ctrl_2__elem': ctrl_2__elem, 'flow_thrown_param__mixin': flow_thrown_param__mixin, 'flow_thrown_cond__mixin': flow_thrown_cond__mixin, 'ctrl_1__mixin': ctrl_1__mixin, 'flow_thrown_param_string__mixin': flow_thrown_param_string__mixin, 'ctrl_2__mixin': ctrl_2__mixin};
