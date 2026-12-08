import 'package:rivus_bench_rt/rt.dart';

int twiceflow_regular_arg_param__pkg(x) {
  p('carrier/carrier.dart:3:5 twiceflow_regular_arg_param__pkg');
  return x + x;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__pkg(a);
  sink(r);
}

int twicectrl_1__pkg(x) {
  p('carrier/carrier.dart:16:5 twicectrl_1__pkg');
  return x + x;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__pkg(a);
  sink(r);
}

String twiceflow_regular_arg_param_string__pkg(x) {
  p('carrier/carrier.dart:29:8 twiceflow_regular_arg_param_string__pkg');
  return x + x;
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = twiceflow_regular_arg_param_string__pkg(a);
  sinkString(r);
}

String twicectrl_2__pkg(x) {
  p('carrier/carrier.dart:42:8 twicectrl_2__pkg');
  return x + x;
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = twicectrl_2__pkg(a);
  sinkString(r);
}
