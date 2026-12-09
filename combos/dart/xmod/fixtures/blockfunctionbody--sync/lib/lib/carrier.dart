import 'package:rivus_bench_rt/rt.dart';

int giveflow_sync_return__xmod(int v) {
  p('lib/lib/carrier.dart:3:5 giveflow_sync_return__xmod');
  return v;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_sync_return__xmod(a);
  sink(r);
}

int givectrl_1__xmod(int v) {
  p('lib/lib/carrier.dart:16:5 givectrl_1__xmod');
  return v;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__xmod(a);
  sink(r);
}

String giveflow_sync_return_string__xmod(String v) {
  p('lib/lib/carrier.dart:29:8 giveflow_sync_return_string__xmod');
  return v;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_sync_return_string__xmod(a);
  sinkString(r);
}

String givectrl_2__xmod(String v) {
  p('lib/lib/carrier.dart:42:8 givectrl_2__xmod');
  return v;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__xmod(a);
  sinkString(r);
}
