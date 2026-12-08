import 'package:rivus_bench_rt/rt.dart';

class Pdflow_primary_arg_field__pkg(final int x, var int y) {
  this {
    p('carrier/carrier.dart:4:3 Pdflow_primary_arg_field__pkg');
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Pdflow_primary_arg_field__pkg(a, -5).x;
  return r;
}

class Pdctrl_1__pkg(final int x, var int y) {
  this {
    p('carrier/carrier.dart:18:3 Pdctrl_1__pkg');
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Pdctrl_1__pkg(a, -5).x;
  return r;
}
