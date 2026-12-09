import 'package:rivus_bench_rt/rt.dart';

class Ilflow_init_list_arg_field__xmod {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__xmod(int v) : a = v, b = 0;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:9:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__xmod(a).a;
  sink(r);
}

class Ilctrl_1__xmod {
  final int a;
  final int b;
  Ilctrl_1__xmod(int v) : a = v, b = 0;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__xmod(a).a;
  sink(r);
}

class Ilflow_init_list_arg_field_string__xmod {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__xmod(String v) : a = v, b = "";
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__xmod(a).a;
  sinkString(r);
}

class Ilctrl_2__xmod {
  final String a;
  final String b;
  Ilctrl_2__xmod(String v) : a = v, b = "";
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__xmod(a).a;
  sinkString(r);
}
