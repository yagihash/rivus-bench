import 'package:rivus_bench_rt/rt.dart';

int mixflow_list_positional__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:3:5 mixflow_list_positional__pkg');
  return x + q;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__pkg(a, q: b);
  return r;
}

int mixctrl_1__pkg(int x, {int q = -5}) {
  p('carrier/carrier.dart:17:5 mixctrl_1__pkg');
  return x + q;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:22:5 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__pkg(a, q: b);
  return r;
}
