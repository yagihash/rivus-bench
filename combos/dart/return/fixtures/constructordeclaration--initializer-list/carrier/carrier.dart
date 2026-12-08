import 'package:rivus_bench_rt/rt.dart';

class Ilflow_init_list_arg_field__pkg {
  final int a;
  final int b;
  Ilflow_init_list_arg_field__pkg(int v) : a = v, b = 0;
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:9:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Ilflow_init_list_arg_field__pkg(a).a;
  return r;
}

class Ilctrl_1__pkg {
  final int a;
  final int b;
  Ilctrl_1__pkg(int v) : a = v, b = 0;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Ilctrl_1__pkg(a).a;
  return r;
}
