import 'package:rivus_bench_rt/rt.dart';

class Rcflow_redirect_arg_field__pkg {
  final int b;

  Rcflow_redirect_arg_field__pkg(int v)
      : this.named(v);

  Rcflow_redirect_arg_field__pkg.named(int y) : b = y {
    p('carrier/carrier.dart:9:34 Rcflow_redirect_arg_field__pkg.named');
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Rcflow_redirect_arg_field__pkg(a).b;
  sink(r);
}

class Rcctrl_1__pkg {
  final int b;

  Rcctrl_1__pkg(int v)
      : this.named(v);

  Rcctrl_1__pkg.named(int y) : b = y {
    p('carrier/carrier.dart:28:17 Rcctrl_1__pkg.named');
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Rcctrl_1__pkg(a).b;
  sink(r);
}

class Rcflow_redirect_arg_field_string__pkg {
  final String b;

  Rcflow_redirect_arg_field_string__pkg(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string__pkg.named(String y) : b = y {
    p('carrier/carrier.dart:47:41 Rcflow_redirect_arg_field_string__pkg.named');
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:52:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string__pkg(a).b;
  sinkString(r);
}

class Rcctrl_2__pkg {
  final String b;

  Rcctrl_2__pkg(String v)
      : this.named(v);

  Rcctrl_2__pkg.named(String y) : b = y {
    p('carrier/carrier.dart:66:17 Rcctrl_2__pkg.named');
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:71:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Rcctrl_2__pkg(a).b;
  sinkString(r);
}
