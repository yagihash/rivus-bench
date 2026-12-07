import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void ctxCallE(int ctxSrc) {
  p('fixture.dart:10:6 ctxCallE');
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
  p('fixture.dart:23:6 flow_thrown_param__call');
  final ctxS = source();
  ctxCallE(ctxS);
}

void flow_thrown_param__generic() {
  p('fixture.dart:29:6 flow_thrown_param__generic');
  final ctxS = source();
  ctxGenE(ctxS);
}

void ctxGenE<T extends int>(T ctxP) {
  p('fixture.dart:35:6 ctxGenE');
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

void flow_thrown_param__closure() {
  p('fixture.dart:49:6 flow_thrown_param__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:52:17 func-lit');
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
    p('fixture.dart:72:8 CtxImplE.run');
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
  p('fixture.dart:86:6 flow_thrown_param__iface');
  final ctxS = source();
  final CtxRunnerE ctxR = CtxImplE();
  ctxR.run(ctxS);
}

class CtxBoxE {
  int f = 0;
}

void flow_thrown_param__field() {
  p('fixture.dart:97:6 flow_thrown_param__field');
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
  p('fixture.dart:114:6 flow_thrown_param__elem');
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
  p('fixture.dart:130:6 ctxCallC');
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
  p('fixture.dart:143:6 ctrl_1__call');
  final ctxS = source();
  ctxCallC(ctxS);
}

void ctrl_1__generic() {
  p('fixture.dart:149:6 ctrl_1__generic');
  final ctxS = source();
  ctxGenC(ctxS);
}

void ctxGenC<T extends int>(T ctxP) {
  p('fixture.dart:155:6 ctxGenC');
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

void ctrl_1__closure() {
  p('fixture.dart:169:6 ctrl_1__closure');
  final ctxSrc = source();
  final ctxCl = () {
    p('fixture.dart:172:17 func-lit');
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
    p('fixture.dart:192:8 CtxImplC.run');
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
  p('fixture.dart:206:6 ctrl_1__iface');
  final ctxS = source();
  final CtxRunnerC ctxR = CtxImplC();
  ctxR.run(ctxS);
}

class CtxBoxC {
  int f = 0;
}

void ctrl_1__field() {
  p('fixture.dart:217:6 ctrl_1__field');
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
  p('fixture.dart:234:6 ctrl_1__elem');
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

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param__call': flow_thrown_param__call, 'flow_thrown_param__generic': flow_thrown_param__generic, 'flow_thrown_param__closure': flow_thrown_param__closure, 'flow_thrown_param__iface': flow_thrown_param__iface, 'flow_thrown_param__field': flow_thrown_param__field, 'flow_thrown_param__elem': flow_thrown_param__elem, 'ctrl_1__call': ctrl_1__call, 'ctrl_1__generic': ctrl_1__generic, 'ctrl_1__closure': ctrl_1__closure, 'ctrl_1__iface': ctrl_1__iface, 'ctrl_1__field': ctrl_1__field, 'ctrl_1__elem': ctrl_1__elem};
