import 'package:rivus_bench_rt/rt.dart';

enum Shadeflow_enum_values_select__pkg { lo, hi }

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:5:6 ctxPkgI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__pkg.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1__pkg { lo, hi }

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__pkg.values[a & 1].index;
  sink(r);
}
