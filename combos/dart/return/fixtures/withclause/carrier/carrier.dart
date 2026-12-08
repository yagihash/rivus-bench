import 'package:rivus_bench_rt/rt.dart';

mixin Wmflow_mixin_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Wmflow_mixin_super_arg__pkg.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__pkg with Wmflow_mixin_super_arg__pkg {}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__pkg();
  final r = h.pass(a);
  return r;
}

mixin Wmctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:22:7 Wmctrl_1__pkg.pass');
    return v;
  }
}

class Whctrl_1__pkg with Wmctrl_1__pkg {}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:30:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__pkg();
  final r = h.pass(a);
  return r;
}
