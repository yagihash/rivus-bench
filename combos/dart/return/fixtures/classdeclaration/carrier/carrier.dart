import 'package:rivus_bench_rt/rt.dart';

class Heldflow_class_method_arg__pkg {
  int give(int v) {
    p('carrier/carrier.dart:4:7 Heldflow_class_method_arg__pkg.give');
    return v;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__pkg();
  final r = h.give(a);
  return r;
}

class Heldctrl_1__pkg {
  int give(int v) {
    p('carrier/carrier.dart:20:7 Heldctrl_1__pkg.give');
    return v;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:26:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__pkg();
  final r = h.give(a);
  return r;
}
