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

class Dotflow_redirect_arg_field_string__pkg {
  final String n;

  factory Dotflow_redirect_arg_field_string__pkg(String n) = Dotflow_redirect_arg_field_string__pkg._;

  Dotflow_redirect_arg_field_string__pkg._(this.n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:43:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__pkg(a).n;
  sinkString(r);
}

class Dotctrl_2__pkg {
  final String n;

  factory Dotctrl_2__pkg(String n) = Dotctrl_2__pkg._;

  Dotctrl_2__pkg._(this.n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__pkg(a).n;
  sinkString(r);
}
