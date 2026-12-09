import 'package:rivus_bench_rt/rt.dart';

int twiceflow_regular_arg_param__xmod(x) {
  p('lib/lib/carrier.dart:3:5 twiceflow_regular_arg_param__xmod');
  return x + x;
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__xmod(a);
  sink(r);
}

int twicectrl_1__xmod(x) {
  p('lib/lib/carrier.dart:16:5 twicectrl_1__xmod');
  return x + x;
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__xmod(a);
  sink(r);
}

String twiceflow_regular_arg_param_string__xmod(x) {
  p('lib/lib/carrier.dart:29:8 twiceflow_regular_arg_param_string__xmod');
  return x + x;
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__xmod(a);
  sinkString(r);
}

String twicectrl_2__xmod(x) {
  p('lib/lib/carrier.dart:42:8 twicectrl_2__xmod');
  return x + x;
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__xmod(a);
  sinkString(r);
}
