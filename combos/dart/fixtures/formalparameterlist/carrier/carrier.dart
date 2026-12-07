import 'package:rivus_bench_rt/rt.dart';

int mixflow_list_positional__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:3:5 mixflow_list_positional__pkg');
  return x + q;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__pkg(a, q: b);
  sink(r);
}

int mixctrl_1__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:17:5 mixctrl_1__pkg');
  return x + q;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__pkg(a, q: b);
  sink(r);
}
