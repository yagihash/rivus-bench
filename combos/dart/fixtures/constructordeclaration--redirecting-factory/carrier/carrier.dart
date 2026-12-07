import 'package:rivus_bench_rt/rt.dart';

class Dotflow_redirect_arg_field__pkg {
  final int n;

  factory Dotflow_redirect_arg_field__pkg(int n) = Dotflow_redirect_arg_field__pkg._;

  Dotflow_redirect_arg_field__pkg._(this.n);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__pkg(a).n;
  sink(r);
}

class Dotctrl_1__pkg {
  final int n;

  factory Dotctrl_1__pkg(int n) = Dotctrl_1__pkg._;

  Dotctrl_1__pkg._(this.n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__pkg(a).n;
  sink(r);
}
