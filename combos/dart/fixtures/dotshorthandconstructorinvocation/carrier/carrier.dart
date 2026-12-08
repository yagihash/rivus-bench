import 'package:rivus_bench_rt/rt.dart';

class Dshflow_new_arg_field__pkg {
  final int n;
  Dshflow_new_arg_field__pkg(this.n);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__pkg b = .new(a);
  sink(b.n);
}

class Dshctrl_1__pkg {
  final int n;
  Dshctrl_1__pkg(this.n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__pkg b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field_string__pkg {
  final String n;
  Dshflow_new_arg_field_string__pkg(this.n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_new_arg_field_string__pkg b = .new(a);
  sinkString(b.n);
}

class Dshctrl_2__pkg {
  final String n;
  Dshctrl_2__pkg(this.n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__pkg b = .new(a);
  sinkString(b.n);
}
