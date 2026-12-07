import 'package:rivus_bench_rt/rt.dart';

class Ffflow_formal_arg_field__pkg {
  final int a;
  Ffflow_formal_arg_field__pkg(this.a);
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:8:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = Ffflow_formal_arg_field__pkg(a).a;
  sink(r);
}

class Ffctrl_1__pkg {
  final int a;
  Ffctrl_1__pkg(this.a);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = Ffctrl_1__pkg(a).a;
  sink(r);
}
