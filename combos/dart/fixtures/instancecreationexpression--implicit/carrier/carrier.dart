import 'package:rivus_bench_rt/rt.dart';

class Bxflow_implicit_arg_field__pkg {
  final int n;
  Bxflow_implicit_arg_field__pkg(this.n);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Bxflow_implicit_arg_field__pkg(a).n;
  sink(r);
}

class Bxctrl_1__pkg {
  final int n;
  Bxctrl_1__pkg(this.n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Bxctrl_1__pkg(a).n;
  sink(r);
}

class Bxflow_implicit_arg_field_string__pkg {
  final String n;
  Bxflow_implicit_arg_field_string__pkg(this.n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Bxflow_implicit_arg_field_string__pkg(a).n;
  sinkString(r);
}

class Bxctrl_2__pkg {
  final String n;
  Bxctrl_2__pkg(this.n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Bxctrl_2__pkg(a).n;
  sinkString(r);
}
