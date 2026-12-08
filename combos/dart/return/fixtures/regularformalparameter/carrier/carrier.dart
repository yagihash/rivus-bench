import 'package:rivus_bench_rt/rt.dart';

int twiceflow_regular_arg_param__pkg(x) {
  p('carrier/carrier.dart:3:5 twiceflow_regular_arg_param__pkg');
  return x + x;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = twiceflow_regular_arg_param__pkg(a);
  return r;
}

int twicectrl_1__pkg(x) {
  p('carrier/carrier.dart:16:5 twicectrl_1__pkg');
  return x + x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = twicectrl_1__pkg(a);
  return r;
}
