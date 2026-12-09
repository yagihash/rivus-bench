import 'package:rivus_bench_rt/rt.dart';

class Pairflow_named_arg_field__xmod<T> {
  final T a;
  Pairflow_named_arg_field__xmod.of(this.a);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:8:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = new Pairflow_named_arg_field__xmod<int>.of(a).a;
  sink(r);
}

class Pairctrl_1__xmod<T> {
  final T a;
  Pairctrl_1__xmod.of(this.a);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = new Pairctrl_1__xmod<int>.of(a).a;
  sink(r);
}

class Pairflow_named_arg_field_string__xmod<T> {
  final T a;
  Pairflow_named_arg_field_string__xmod.of(this.a);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = new Pairflow_named_arg_field_string__xmod<String>.of(a).a;
  sinkString(r);
}

class Pairctrl_2__xmod<T> {
  final T a;
  Pairctrl_2__xmod.of(this.a);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = new Pairctrl_2__xmod<String>.of(a).a;
  sinkString(r);
}
