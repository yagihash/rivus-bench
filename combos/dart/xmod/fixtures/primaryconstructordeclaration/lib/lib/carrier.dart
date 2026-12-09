import 'package:rivus_bench_rt/rt.dart';

class Pdflow_primary_arg_field__xmod(final int x, var int y) {
  this {
    p('lib/lib/carrier.dart:4:3 Pdflow_primary_arg_field__xmod');
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:9:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__xmod(a, -5).x;
  sink(r);
}

class Pdctrl_1__xmod(final int x, var int y) {
  this {
    p('lib/lib/carrier.dart:18:3 Pdctrl_1__xmod');
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__xmod(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field_string__xmod(final String x, var String y) {
  this {
    p('lib/lib/carrier.dart:32:3 Pdflow_primary_arg_field_string__xmod');
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__xmod(a, "mark").x;
  sinkString(r);
}

class Pdctrl_2__xmod(final String x, var String y) {
  this {
    p('lib/lib/carrier.dart:46:3 Pdctrl_2__xmod');
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:51:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__xmod(a, "mark").x;
  sinkString(r);
}
