import 'package:rivus_bench_rt/rt.dart';

class Dshflow_new_arg_field__pkg {
  final int n;
  Dshflow_new_arg_field__pkg(this.n);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__pkg b = .new(a);
  return b.n;
}

class Dshctrl_1__pkg {
  final int n;
  Dshctrl_1__pkg(this.n);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__pkg b = .new(a);
  return b.n;
}
