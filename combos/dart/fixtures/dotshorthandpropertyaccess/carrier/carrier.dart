import 'package:rivus_bench_rt/rt.dart';

class Dshflow_static_field__pkg {
  final int n;
  Dshflow_static_field__pkg(this.n);
  static Dshflow_static_field__pkg last = Dshflow_static_field__pkg(0);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  Dshflow_static_field__pkg.last = Dshflow_static_field__pkg(a);
  final Dshflow_static_field__pkg b = .last;
  sink(b.n);
}

class Dshctrl_1__pkg {
  final int n;
  Dshctrl_1__pkg(this.n);
  static Dshctrl_1__pkg last = Dshctrl_1__pkg(0);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:24:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  Dshctrl_1__pkg.last = Dshctrl_1__pkg(a);
  final Dshctrl_1__pkg b = .last;
  sink(b.n);
}

class Dshflow_static_field_string__pkg {
  final String n;
  Dshflow_static_field_string__pkg(this.n);
  static Dshflow_static_field_string__pkg last = Dshflow_static_field_string__pkg("");
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  Dshflow_static_field_string__pkg.last = Dshflow_static_field_string__pkg(a);
  final Dshflow_static_field_string__pkg b = .last;
  sinkString(b.n);
}

class Dshctrl_2__pkg {
  final String n;
  Dshctrl_2__pkg(this.n);
  static Dshctrl_2__pkg last = Dshctrl_2__pkg("");
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:54:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  Dshctrl_2__pkg.last = Dshctrl_2__pkg(a);
  final Dshctrl_2__pkg b = .last;
  sinkString(b.n);
}
