import 'package:rivus_bench_rt/rt.dart';

int kflow_left__pkg(int v) {
  p('carrier/carrier.dart:3:5 kflow_left__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__pkg(l0);
  final rr = kflow_left__pkg(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

int kctrl_1__pkg(int v) {
  p('carrier/carrier.dart:21:5 kctrl_1__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:28:6 ctxPkgC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__pkg(l0);
  final rr = kctrl_1__pkg(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

String kflow_left_string__pkg(String v) {
  p('carrier/carrier.dart:39:8 kflow_left_string__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxPkgSI(String ctxSrc) {
  p('carrier/carrier.dart:46:6 ctxPkgSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__pkg(l0);
  final rr = kflow_left_string__pkg(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

String kctrl_2__pkg(String v) {
  p('carrier/carrier.dart:57:8 kctrl_2__pkg');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:64:6 ctxPkgSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__pkg(l0);
  final rr = kctrl_2__pkg(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}
