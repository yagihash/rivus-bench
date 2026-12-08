import 'package:rivus_bench_rt/rt.dart';

class Bxflow_implicit_arg_field__pkg {
  final int n;
  Bxflow_implicit_arg_field__pkg(this.n);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__pkg(a).n;
  return r;
}

class Bxctrl_1__pkg {
  final int n;
  Bxctrl_1__pkg(this.n);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__pkg(a).n;
  return r;
}
