import 'package:rivus_bench_rt/rt.dart';

int idfnflow_fn_arg_result__xmod(int a) {
  p('lib/lib/carrier.dart:3:5 idfnflow_fn_arg_result__xmod');
  return a;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__xmod(a);
  sink(r);
}

int idfnctrl_1__xmod(int a) {
  p('lib/lib/carrier.dart:16:5 idfnctrl_1__xmod');
  return a;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__xmod(a);
  sink(r);
}

String idfnflow_fn_arg_result_string__xmod(String a) {
  p('lib/lib/carrier.dart:29:8 idfnflow_fn_arg_result_string__xmod');
  return a;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final u = "c20";
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result_string__xmod(a);
  sinkString(r);
}

String idfnctrl_2__xmod(String a) {
  p('lib/lib/carrier.dart:42:8 idfnctrl_2__xmod');
  return a;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final r = idfnctrl_2__xmod(a);
  sinkString(r);
}
