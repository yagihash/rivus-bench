import 'package:rivus_bench_rt/rt.dart';

class Dshflow_static_call__xmod {
  final int n;
  Dshflow_static_call__xmod(this.n);
  static Dshflow_static_call__xmod make(int n) {
    p('lib/lib/carrier.dart:6:36 Dshflow_static_call__xmod.make');
    final r = Dshflow_static_call__xmod(n);
    return r;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_static_call__xmod b = .make(a);
  sink(b.n);
}

class Dshctrl_1__xmod {
  final int n;
  Dshctrl_1__xmod(this.n);
  static Dshctrl_1__xmod make(int n) {
    p('lib/lib/carrier.dart:24:26 Dshctrl_1__xmod.make');
    final r = Dshctrl_1__xmod(n);
    return r;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__xmod b = .make(a);
  sink(b.n);
}

class Dshflow_static_call_string__xmod {
  final String n;
  Dshflow_static_call_string__xmod(this.n);
  static Dshflow_static_call_string__xmod make(String n) {
    p('lib/lib/carrier.dart:42:43 Dshflow_static_call_string__xmod.make');
    final r = Dshflow_static_call_string__xmod(n);
    return r;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:49:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_static_call_string__xmod b = .make(a);
  sinkString(b.n);
}

class Dshctrl_2__xmod {
  final String n;
  Dshctrl_2__xmod(this.n);
  static Dshctrl_2__xmod make(String n) {
    p('lib/lib/carrier.dart:60:26 Dshctrl_2__xmod.make');
    final r = Dshctrl_2__xmod(n);
    return r;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:67:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__xmod b = .make(a);
  sinkString(b.n);
}
