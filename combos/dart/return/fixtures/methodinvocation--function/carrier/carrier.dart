import 'package:rivus_bench_rt/rt.dart';

int idfnflow_fn_arg_result__pkg(int a) {
  p('carrier/carrier.dart:3:5 idfnflow_fn_arg_result__pkg');
  return a;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final u = 20;
  final a = ctxSrc;
  final r = idfnflow_fn_arg_result__pkg(a);
  return r;
}

int idfnctrl_1__pkg(int a) {
  p('carrier/carrier.dart:16:5 idfnctrl_1__pkg');
  return a;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final r = idfnctrl_1__pkg(a);
  return r;
}
