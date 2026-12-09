import 'package:rivus_bench_rt/rt.dart';

class Fiflow_init_arg_field__xmod {
  final int b;
  Fiflow_init_arg_field__xmod(int v) : this.b = v;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__xmod(a).b;
  sink(r);
}

class Fictrl_1__xmod {
  final int b;
  Fictrl_1__xmod(int v) : this.b = v;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__xmod(a).b;
  sink(r);
}

class Fiflow_init_arg_field_string__xmod {
  final String b;
  Fiflow_init_arg_field_string__xmod(String v) : this.b = v;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Fiflow_init_arg_field_string__xmod(a).b;
  sinkString(r);
}

class Fictrl_2__xmod {
  final String b;
  Fictrl_2__xmod(String v) : this.b = v;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Fictrl_2__xmod(a).b;
  sinkString(r);
}
