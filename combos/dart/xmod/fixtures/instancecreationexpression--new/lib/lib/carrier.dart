import 'package:rivus_bench_rt/rt.dart';

class Bxflow_new_arg_field__xmod {
  final int n;
  Bxflow_new_arg_field__xmod(this.n);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = new Bxflow_new_arg_field__xmod(a).n;
  sink(r);
}

class Bxctrl_1__xmod {
  final int n;
  Bxctrl_1__xmod(this.n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = new Bxctrl_1__xmod(a).n;
  sink(r);
}

class Bxflow_new_arg_field_string__xmod {
  final String n;
  Bxflow_new_arg_field_string__xmod(this.n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Bxflow_new_arg_field_string__xmod(a).n;
  sinkString(r);
}

class Bxctrl_2__xmod {
  final String n;
  Bxctrl_2__xmod(this.n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Bxctrl_2__xmod(a).n;
  sinkString(r);
}
