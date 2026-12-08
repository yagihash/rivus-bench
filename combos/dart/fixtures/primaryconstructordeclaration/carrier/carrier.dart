import 'package:rivus_bench_rt/rt.dart';

class Pdflow_primary_arg_field__pkg(final int x, var int y) {
  this {
    p('carrier/carrier.dart:4:3 Pdflow_primary_arg_field__pkg');
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__pkg(a, -5).x;
  sink(r);
}

class Pdctrl_1__pkg(final int x, var int y) {
  this {
    p('carrier/carrier.dart:18:3 Pdctrl_1__pkg');
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__pkg(a, -5).x;
  sink(r);
}

class Pdflow_primary_arg_field_string__pkg(final String x, var String y) {
  this {
    p('carrier/carrier.dart:32:3 Pdflow_primary_arg_field_string__pkg');
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Pdflow_primary_arg_field_string__pkg(a, "mark").x;
  sinkString(r);
}

class Pdctrl_2__pkg(final String x, var String y) {
  this {
    p('carrier/carrier.dart:46:3 Pdctrl_2__pkg');
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Pdctrl_2__pkg(a, "mark").x;
  sinkString(r);
}
