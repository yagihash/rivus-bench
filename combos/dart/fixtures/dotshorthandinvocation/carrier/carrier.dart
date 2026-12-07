import 'package:rivus_bench_rt/rt.dart';

class Dshflow_static_call__pkg {
  final int n;
  Dshflow_static_call__pkg(this.n);
  static Dshflow_static_call__pkg make(int n) {
    p('carrier/carrier.dart:6:35 Dshflow_static_call__pkg.make');
    final r = Dshflow_static_call__pkg(n);
    return r;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__pkg b = .make(a);
  sink(b.n);
}

class Dshctrl_1__pkg {
  final int n;
  Dshctrl_1__pkg(this.n);
  static Dshctrl_1__pkg make(int n) {
    p('carrier/carrier.dart:24:25 Dshctrl_1__pkg.make');
    final r = Dshctrl_1__pkg(n);
    return r;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__pkg b = .make(a);
  sink(b.n);
}
