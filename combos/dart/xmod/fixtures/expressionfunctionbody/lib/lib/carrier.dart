import 'package:rivus_bench_rt/rt.dart';

int giveflow_arrow_body_result__xmod(int v) => v; // @p 47-48 lib/lib/carrier.dart:3:5 giveflow_arrow_body_result__xmod

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:5:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__xmod(a);
  sink(r);
}

int givectrl_1__xmod(int v) => v; // @p 31-32 lib/lib/carrier.dart:13:5 givectrl_1__xmod

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__xmod(a);
  sink(r);
}

String giveflow_arrow_body_result_string__xmod(String v) => v; // @p 60-61 lib/lib/carrier.dart:23:8 giveflow_arrow_body_result_string__xmod

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:25:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = giveflow_arrow_body_result_string__xmod(a);
  sinkString(r);
}

String givectrl_2__xmod(String v) => v; // @p 37-38 lib/lib/carrier.dart:33:8 givectrl_2__xmod

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:35:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = givectrl_2__xmod(a);
  sinkString(r);
}
