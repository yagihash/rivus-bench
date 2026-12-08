import 'package:rivus_bench_rt/rt.dart';

class Fiflow_init_arg_field__pkg {
  final int b;
  Fiflow_init_arg_field__pkg(int v) : this.b = v;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__pkg(a).b;
  sink(r);
}

class Fictrl_1__pkg {
  final int b;
  Fictrl_1__pkg(int v) : this.b = v;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__pkg(a).b;
  sink(r);
}

class Fiflow_init_arg_field_string__pkg {
  final String b;
  Fiflow_init_arg_field_string__pkg(String v) : this.b = v;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__pkg(a).b;
  sinkString(r);
}

class Fictrl_2__pkg {
  final String b;
  Fictrl_2__pkg(String v) : this.b = v;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__pkg(a).b;
  sinkString(r);
}
