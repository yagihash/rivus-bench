import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int ctxCallE(int ctxSrc) {
  p('fixture.dart:10:5 ctxCallE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__call() {
  p('fixture.dart:22:6 flow_thrown_param__call');
  final ctxS = source();
  final ctxR = ctxCallE(ctxS);
  sink(ctxR);
}

void flow_thrown_param__generic() {
  p('fixture.dart:29:6 flow_thrown_param__generic');
  final ctxS = source();
  final ctxR = ctxGenE(ctxS);
  sink(ctxR);
}

int ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:36:5 ctxGenE');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void flow_thrown_param__closure() {
  p('fixture.dart:49:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:52:17 func-lit');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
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
    p('fixture.dart:72:7 CtxImplE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void flow_thrown_param__iface() {
  p('fixture.dart:85:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxE {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:96:8 CtxBoxE.run');
    final u = 30;
    var x = 20;
    try {
      throw ctxSrc;
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void flow_thrown_param__field() {
  p('fixture.dart:109:6 flow_thrown_param__field');
  final ctxS = source();
  final ctxB = CtxBoxE();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemE(int ctxSrc) {
  p('fixture.dart:118:11 ctxElemE');
  final u = 30;
  var x = 20;
  try {
    throw ctxSrc;
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void flow_thrown_param__elem() {
  p('fixture.dart:130:6 flow_thrown_param__elem');
  final ctxS = source();
  final ctxE = ctxElemE(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

int ctxCallC(int ctxSrc) {
  p('fixture.dart:138:5 ctxCallC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__call() {
  p('fixture.dart:150:6 ctrl_1__call');
  final ctxS = source();
  final ctxR = ctxCallC(ctxS);
  sink(ctxR);
}

void ctrl_1__generic() {
  p('fixture.dart:157:6 ctrl_1__generic');
  final ctxS = source();
  final ctxR = ctxGenC(ctxS);
  sink(ctxR);
}

int ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:164:5 ctxGenC');
  final int ctxSrc = ctxP;
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return x;
}

void ctrl_1__closure() {
  p('fixture.dart:177:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:180:17 func-lit');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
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
    p('fixture.dart:200:7 CtxImplC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } on int catch (e) {
      x = e;
    }
    return x;
  }
}

void ctrl_1__iface() {
  p('fixture.dart:213:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  final ctxV = ctxR.run(ctxS);
  sink(ctxV);
}

class CtxBoxC {
  int f = 0;

  void run(int ctxSrc) {
    p('fixture.dart:224:8 CtxBoxC.run');
    final u = 30;
    var x = ctxSrc;
    try {
      throw 10;
    } on int catch (e) {
      x = e;
    }
    this.f = x;
  }
}

void ctrl_1__field() {
  p('fixture.dart:237:6 ctrl_1__field');
  final ctxS = source();
  final ctxB = CtxBoxC();
  ctxB.run(ctxS);
  final ctxR = ctxB.f;
  sink(ctxR);
}

List<int> ctxElemC(int ctxSrc) {
  p('fixture.dart:246:11 ctxElemC');
  final u = 30;
  var x = ctxSrc;
  try {
    throw 10;
  } on int catch (e) {
    x = e;
  }
  return <int>[x];
}

void ctrl_1__elem() {
  p('fixture.dart:258:6 ctrl_1__elem');
  final ctxS = source();
  final ctxE = ctxElemC(ctxS);
  final ctxR = ctxE[0];
  sink(ctxR);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
