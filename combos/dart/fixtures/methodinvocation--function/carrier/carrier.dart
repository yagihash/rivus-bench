import 'package:rivus_bench_rt/rt.dart';

int idfnflow_fn_arg_result__pkg(int a) {
  p('carrier/carrier.dart:3:5 idfnflow_fn_arg_result__pkg');
  return a;
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__pkg(a);
  sink(r);
}

int idfnctrl_1__pkg(int a) {
  p('carrier/carrier.dart:16:5 idfnctrl_1__pkg');
  return a;
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__pkg(a);
  sink(r);
}
