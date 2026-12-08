import 'package:rivus_bench_rt/rt.dart';

class Bxflow_tearoff_arg_field__pkg {
  final int n;
  Bxflow_tearoff_arg_field__pkg.named(this.n);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__pkg.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__pkg {
  final int n;
  Bxctrl_1__pkg.named(this.n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__pkg.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field_string__pkg {
  final String n;
  Bxflow_tearoff_arg_field_string__pkg.named(this.n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:36:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__pkg.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_2__pkg {
  final String n;
  Bxctrl_2__pkg.named(this.n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:50:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__pkg.named;
  final r = f(a).n;
  sinkString(r);
}
