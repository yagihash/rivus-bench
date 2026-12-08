import 'package:rivus_bench_rt/rt.dart';

class Fiflow_init_arg_field__pkg {
  final int b;
  Fiflow_init_arg_field__pkg(int v) : this.b = v;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Fiflow_init_arg_field__pkg(a).b;
  return r;
}

class Fictrl_1__pkg {
  final int b;
  Fictrl_1__pkg(int v) : this.b = v;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Fictrl_1__pkg(a).b;
  return r;
}
