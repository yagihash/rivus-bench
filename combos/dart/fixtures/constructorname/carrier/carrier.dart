import 'package:rivus_bench_rt/rt.dart';

class Pairflow_named_arg_field__pkg<T> {
  final T a;
  Pairflow_named_arg_field__pkg.of(this.a);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__pkg<int>.of(a).a;
  sink(r);
}

class Pairctrl_1__pkg<T> {
  final T a;
  Pairctrl_1__pkg.of(this.a);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__pkg<int>.of(a).a;
  sink(r);
}

class Pairflow_named_arg_field_string__pkg<T> {
  final T a;
  Pairflow_named_arg_field_string__pkg.of(this.a);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__pkg<String>.of(a).a;
  sinkString(r);
}

class Pairctrl_2__pkg<T> {
  final T a;
  Pairctrl_2__pkg.of(this.a);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__pkg<String>.of(a).a;
  sinkString(r);
}
