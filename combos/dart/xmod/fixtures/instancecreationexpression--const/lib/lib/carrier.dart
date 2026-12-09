import 'package:rivus_bench_rt/rt.dart';

class Csflow_const_arg__xmod {
  final int n;
  const Csflow_const_arg__xmod(this.n);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = const Csflow_const_arg__xmod(-5).n + a;
  sink(r);
}

class Csctrl_1__xmod {
  final int n;
  const Csctrl_1__xmod(this.n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = const Csctrl_1__xmod(-5).n + a;
  sink(r);
}

class Csflow_const_arg_string__xmod {
  final String n;
  const Csflow_const_arg_string__xmod(this.n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = const Csflow_const_arg_string__xmod("mark").n + a;
  sinkString(r);
}

class Csctrl_2__xmod {
  final String n;
  const Csctrl_2__xmod(this.n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = const Csctrl_2__xmod("mark").n + a;
  sinkString(r);
}
