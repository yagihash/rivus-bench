import 'package:rivus_bench_rt/rt.dart';

class Dotflow_redirect_arg_field__xmod {
  final int n;

  factory Dotflow_redirect_arg_field__xmod(int n) = Dotflow_redirect_arg_field__xmod._;

  Dotflow_redirect_arg_field__xmod._(this.n);
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final r = Dotflow_redirect_arg_field__xmod(a).n;
  sink(r);
}

class Dotctrl_1__xmod {
  final int n;

  factory Dotctrl_1__xmod(int n) = Dotctrl_1__xmod._;

  Dotctrl_1__xmod._(this.n);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:27:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final r = Dotctrl_1__xmod(a).n;
  sink(r);
}

class Dotflow_redirect_arg_field_string__xmod {
  final String n;

  factory Dotflow_redirect_arg_field_string__xmod(String n) = Dotflow_redirect_arg_field_string__xmod._;

  Dotflow_redirect_arg_field_string__xmod._(this.n);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:43:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string__xmod(a).n;
  sinkString(r);
}

class Dotctrl_2__xmod {
  final String n;

  factory Dotctrl_2__xmod(String n) = Dotctrl_2__xmod._;

  Dotctrl_2__xmod._(this.n);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final r = Dotctrl_2__xmod(a).n;
  sinkString(r);
}
