import 'package:rivus_bench_rt/rt.dart';

class Dshflow_new_arg_field__xmod {
  final int n;
  Dshflow_new_arg_field__xmod(this.n);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final Dshflow_new_arg_field__xmod b = .new(a);
  sink(b.n);
}

class Dshctrl_1__xmod {
  final int n;
  Dshctrl_1__xmod(this.n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final Dshctrl_1__xmod b = .new(a);
  sink(b.n);
}

class Dshflow_new_arg_field_string__xmod {
  final String n;
  Dshflow_new_arg_field_string__xmod(this.n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final Dshflow_new_arg_field_string__xmod b = .new(a);
  sinkString(b.n);
}

class Dshctrl_2__xmod {
  final String n;
  Dshctrl_2__xmod(this.n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final Dshctrl_2__xmod b = .new(a);
  sinkString(b.n);
}
