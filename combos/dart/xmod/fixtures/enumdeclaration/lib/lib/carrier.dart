import 'package:rivus_bench_rt/rt.dart';

enum Shadeflow_enum_values_select__xmod { lo, hi }

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:5:6 ctxXmodI');
  final a = ctxSrc;
  final u = 20;
  final r = Shadeflow_enum_values_select__xmod.values[a & 1].index;
  sink(r);
}

enum Shadectrl_1__xmod { lo, hi }

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Shadectrl_1__xmod.values[a & 1].index;
  sink(r);
}
