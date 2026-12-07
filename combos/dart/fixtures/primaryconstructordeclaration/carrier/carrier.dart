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
