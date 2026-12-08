import 'package:rivus_bench_rt/rt.dart';

class Csflow_const_arg__pkg {
  final int n;
  const Csflow_const_arg__pkg(this.n);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__pkg(-5).n + a;
  sink(r);
}

class Csctrl_1__pkg {
  final int n;
  const Csctrl_1__pkg(this.n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__pkg(-5).n + a;
  sink(r);
}

class Csflow_const_arg_string__pkg {
  final String n;
  const Csflow_const_arg_string__pkg(this.n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__pkg("mark").n + a;
  sinkString(r);
}

class Csctrl_2__pkg {
  final String n;
  const Csctrl_2__pkg(this.n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__pkg("mark").n + a;
  sinkString(r);
}
