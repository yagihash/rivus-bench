import 'package:rivus_bench_rt/rt.dart';

class Bxflow_tearoff_arg_field__pkg {
  final int n;
  Bxflow_tearoff_arg_field__pkg.named(this.n);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__pkg.named;
  final r = f(a).n;
  return r;
}

class Bxctrl_1__pkg {
  final int n;
  Bxctrl_1__pkg.named(this.n);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__pkg.named;
  final r = f(a).n;
  return r;
}
