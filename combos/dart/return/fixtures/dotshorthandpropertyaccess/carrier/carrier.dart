import 'package:rivus_bench_rt/rt.dart';

class Dshflow_static_field__pkg {
  final int n;
  Dshflow_static_field__pkg(this.n);
  static Dshflow_static_field__pkg last = Dshflow_static_field__pkg(0);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__pkg.last = Dshflow_static_field__pkg(a);
  final Dshflow_static_field__pkg b = .last;
  return b.n;
}

class Dshctrl_1__pkg {
  final int n;
  Dshctrl_1__pkg(this.n);
  static Dshctrl_1__pkg last = Dshctrl_1__pkg(0);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:24:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__pkg.last = Dshctrl_1__pkg(a);
  final Dshctrl_1__pkg b = .last;
  return b.n;
}
