import 'package:rivus_bench_rt/rt.dart';

class Ffflow_formal_arg_field__pkg {
  final int a;
  Ffflow_formal_arg_field__pkg(this.a);
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__pkg(a).a;
  return r;
}

class Ffctrl_1__pkg {
  final int a;
  Ffctrl_1__pkg(this.a);
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__pkg(a).a;
  return r;
}
