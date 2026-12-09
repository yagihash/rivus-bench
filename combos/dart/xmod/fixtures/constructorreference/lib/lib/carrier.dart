import 'package:rivus_bench_rt/rt.dart';

class Bxflow_tearoff_arg_field__xmod {
  final int n;
  Bxflow_tearoff_arg_field__xmod.named(this.n);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final f = Bxflow_tearoff_arg_field__xmod.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_1__xmod {
  final int n;
  Bxctrl_1__xmod.named(this.n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:22:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final f = Bxctrl_1__xmod.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field_string__xmod {
  final String n;
  Bxflow_tearoff_arg_field_string__xmod.named(this.n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:36:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string__xmod.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_2__xmod {
  final String n;
  Bxctrl_2__xmod.named(this.n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final f = Bxctrl_2__xmod.named;
  final r = f(a).n;
  sinkString(r);
}
