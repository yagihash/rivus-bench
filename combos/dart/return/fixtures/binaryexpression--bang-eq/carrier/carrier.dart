import 'package:rivus_bench_rt/rt.dart';

int kflow_left__pkg(int v) {
  p('carrier/carrier.dart:3:5 kflow_left__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__pkg(l0);
  final rr = kflow_left__pkg(r0);
  final r = l != rr;
  return r ? 1 : 0;
}

int kctrl_1__pkg(int v) {
  p('carrier/carrier.dart:21:5 kctrl_1__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:28:5 ctxPkgC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__pkg(l0);
  final rr = kctrl_1__pkg(r0);
  final r = l != rr;
  return r ? 1 : 0;
}
