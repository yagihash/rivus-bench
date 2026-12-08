import 'package:rivus_bench_rt/rt.dart';

class Pairflow_named_arg_field__pkg<T> {
  final T a;
  Pairflow_named_arg_field__pkg.of(this.a);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__pkg<int>.of(a).a;
  return r;
}

class Pairctrl_1__pkg<T> {
  final T a;
  Pairctrl_1__pkg.of(this.a);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__pkg<int>.of(a).a;
  return r;
}
