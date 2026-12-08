import 'package:rivus_bench_rt/rt.dart';

int growflow_default_kept_arg__pkg(int x, [int y = -5]) {
  p('carrier/carrier.dart:3:5 growflow_default_kept_arg__pkg');
  return x + y;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__pkg(a);
  final r2 = growflow_default_kept_arg__pkg(-5, b);
  final r = r1 + r2;
  return r;
}

int growctrl_1__pkg(int x, [int y = -5]) {
  p('carrier/carrier.dart:19:5 growctrl_1__pkg');
  return x + y;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:24:5 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__pkg(a);
  final r2 = growctrl_1__pkg(-5, b);
  final r = r1 + r2;
  return r;
}
