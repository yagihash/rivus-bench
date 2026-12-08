import 'package:rivus_bench_rt/rt.dart';

class Rcflow_redirect_arg_field__pkg {
  final int b;

  Rcflow_redirect_arg_field__pkg(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__pkg.named(int y) : b = y {
    p('carrier/carrier.dart:9:34 Rcflow_redirect_arg_field__pkg.named');
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__pkg(a).b;
  return r;
}

class Rcctrl_1__pkg {
  final int b;

  Rcctrl_1__pkg(int v)
      : this.named(v);

  Rcctrl_1__pkg.named(int y) : b = y {
    p('carrier/carrier.dart:28:17 Rcctrl_1__pkg.named');
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__pkg(a).b;
  return r;
}
