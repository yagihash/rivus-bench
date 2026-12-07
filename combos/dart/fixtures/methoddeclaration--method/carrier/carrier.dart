import 'package:rivus_bench_rt/rt.dart';

class Mtflow_method_arg_result__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Mtflow_method_arg_result__pkg.pass');
    return v;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__pkg();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:20:7 Mtctrl_1__pkg.pass');
    return v;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:26:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__pkg();
  final r = o.pass(a);
  sink(r);
}
