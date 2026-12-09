import 'package:rivus_bench_rt/rt.dart';

class Dshflow_static_field__xmod {
  final int n;
  Dshflow_static_field__xmod(this.n);
  static Dshflow_static_field__xmod last = Dshflow_static_field__xmod(0);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:9:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__xmod.last = Dshflow_static_field__xmod(a);
  final Dshflow_static_field__xmod b = .last;
  sink(b.n);
}

class Dshctrl_1__xmod {
  final int n;
  Dshctrl_1__xmod(this.n);
  static Dshctrl_1__xmod last = Dshctrl_1__xmod(0);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:24:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__xmod.last = Dshctrl_1__xmod(a);
  final Dshctrl_1__xmod b = .last;
  sink(b.n);
}

class Dshflow_static_field_string__xmod {
  final String n;
  Dshflow_static_field_string__xmod(this.n);
  static Dshflow_static_field_string__xmod last = Dshflow_static_field_string__xmod("");
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__xmod.last = Dshflow_static_field_string__xmod(a);
  final Dshflow_static_field_string__xmod b = .last;
  sinkString(b.n);
}

class Dshctrl_2__xmod {
  final String n;
  Dshctrl_2__xmod(this.n);
  static Dshctrl_2__xmod last = Dshctrl_2__xmod("");
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:54:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__xmod.last = Dshctrl_2__xmod(a);
  final Dshctrl_2__xmod b = .last;
  sinkString(b.n);
}
