import 'package:rivus_bench_rt/rt.dart';

class Ffflow_formal_arg_field__xmod {
  final int a;
  Ffflow_formal_arg_field__xmod(this.a);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__xmod(a).a;
  sink(r);
}

class Ffctrl_1__xmod {
  final int a;
  Ffctrl_1__xmod(this.a);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__xmod(a).a;
  sink(r);
}

class Ffflow_formal_arg_field_string__xmod {
  final String a;
  Ffflow_formal_arg_field_string__xmod(this.a);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Ffflow_formal_arg_field_string__xmod(a).a;
  sinkString(r);
}

class Ffctrl_2__xmod {
  final String a;
  Ffctrl_2__xmod(this.a);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Ffctrl_2__xmod(a).a;
  sinkString(r);
}
