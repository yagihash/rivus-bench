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

class Dshflow_static_call_string__pkg {
  final String n;
  Dshflow_static_call_string__pkg(this.n);
  static Dshflow_static_call_string__pkg make(String n) {
    p('carrier/carrier.dart:42:42 Dshflow_static_call_string__pkg.make');
    final r = Dshflow_static_call_string__pkg(n);
    return r;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:49:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__pkg b = .make(a);
  sinkString(b.n);
}

class Dshctrl_2__pkg {
  final String n;
  Dshctrl_2__pkg(this.n);
  static Dshctrl_2__pkg make(String n) {
    p('carrier/carrier.dart:60:25 Dshctrl_2__pkg.make');
    final r = Dshctrl_2__pkg(n);
    return r;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:67:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__pkg b = .make(a);
  sinkString(b.n);
}
