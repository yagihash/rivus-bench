import 'package:rivus_bench_rt/rt.dart';

mixin Passflow_mixin_method_arg__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:4:7 Passflow_mixin_method_arg__pkg.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__pkg with Passflow_mixin_method_arg__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__pkg();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:21:7 Passctrl_1__pkg.pass');
    return x;
  }
}
class Hostctrl_1__pkg with Passctrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:28:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__pkg();
  final r = h.pass(a);
  sink(r);
}
