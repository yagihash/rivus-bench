import 'package:rivus_bench_rt/rt.dart';

int kflow_left__xmod(int v) {
  p('lib/lib/carrier.dart:3:5 kflow_left__xmod');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__xmod(l0);
  final rr = kflow_left__xmod(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

int kctrl_1__xmod(int v) {
  p('lib/lib/carrier.dart:21:5 kctrl_1__xmod');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as int;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:28:6 ctxXmodC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__xmod(l0);
  final rr = kctrl_1__xmod(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kflow_left_string__xmod(String v) {
  p('lib/lib/carrier.dart:39:8 kflow_left_string__xmod');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxXmodSI(String ctxSrc) {
  p('lib/lib/carrier.dart:46:6 ctxXmodSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__xmod(l0);
  final rr = kflow_left_string__xmod(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}

String kctrl_2__xmod(String v) {
  p('lib/lib/carrier.dart:57:8 kctrl_2__xmod');
  final Object o = v;
  final Object r = o is String ? o.substring(o.length - 1) : (o as int) & 1;
  return r as String;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:64:6 ctxXmodSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__xmod(l0);
  final rr = kctrl_2__xmod(r0);
  final r = l != rr;
  sink(r ? 1 : 0);
}
