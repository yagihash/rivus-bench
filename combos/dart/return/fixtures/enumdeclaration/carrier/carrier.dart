import 'package:rivus_bench_rt/rt.dart';

enum Shadeflow_enum_values_select__pkg { lo, hi }

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:5:5 ctxPkgI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__pkg.values[a & 1].index;
  return r;
}

enum Shadectrl_1__pkg { lo, hi }

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__pkg.values[a & 1].index;
  return r;
}
