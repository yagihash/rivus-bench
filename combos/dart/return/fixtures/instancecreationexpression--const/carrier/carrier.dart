import 'package:rivus_bench_rt/rt.dart';

class Csflow_const_arg__pkg {
  final int n;
  const Csflow_const_arg__pkg(this.n);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__pkg(-5).n + a;
  return r;
}

class Csctrl_1__pkg {
  final int n;
  const Csctrl_1__pkg(this.n);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__pkg(-5).n + a;
  return r;
}
