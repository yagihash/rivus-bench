import 'package:rivus_bench_rt/rt.dart';

class Ilflow_init_list_arg_field__pkg {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__pkg(int v) : a = v, b = 0;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__pkg(a).a;
  sink(r);
}

class Ilctrl_1__pkg {
  final int a;
  final int b;
  Ilctrl_1__pkg(int v) : a = v, b = 0;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__pkg(a).a;
  sink(r);
}

class Ilflow_init_list_arg_field_string__pkg {
  final String a;
  final String b;
  Ilflow_init_list_arg_field_string__pkg(String v) : a = v, b = "";
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ilflow_init_list_arg_field_string__pkg(a).a;
  sinkString(r);
}

class Ilctrl_2__pkg {
  final String a;
  final String b;
  Ilctrl_2__pkg(String v) : a = v, b = "";
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ilctrl_2__pkg(a).a;
  sinkString(r);
}
