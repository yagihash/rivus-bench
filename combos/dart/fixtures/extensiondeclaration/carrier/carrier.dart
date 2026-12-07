import 'package:rivus_bench_rt/rt.dart';

class Bxflow_extension_method_arg__pkg {
  int v = 0;
}

extension BxExtflow_extension_method_arg__pkg on Bxflow_extension_method_arg__pkg {
  int add(int by) {
    p('carrier/carrier.dart:8:7 BxExtflow_extension_method_arg__pkg.add');
    return v + by;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:14:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__pkg();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__pkg {
  int v = 0;
}

extension BxExtctrl_1__pkg on Bxctrl_1__pkg {
  int add(int by) {
    p('carrier/carrier.dart:28:7 BxExtctrl_1__pkg.add');
    return v + by;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:34:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__pkg();
  final r = b.add(a);
  sink(r);
}
