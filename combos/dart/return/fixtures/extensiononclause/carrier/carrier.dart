import 'package:rivus_bench_rt/rt.dart';

class Bqflow_extension_on_sub_method_arg__pkg {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__pkg extends Bqflow_extension_on_sub_method_arg__pkg {}

extension SqExtflow_extension_on_sub_method_arg__pkg on Sqflow_extension_on_sub_method_arg__pkg {
  int addSub(int by) {
    p('carrier/carrier.dart:10:7 SqExtflow_extension_on_sub_method_arg__pkg.addSub');
    return v + by;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__pkg();
  final r = s.addSub(a);
  return r;
}

class Bqctrl_1__pkg {
  int v = 0;
}

class Sqctrl_1__pkg extends Bqctrl_1__pkg {}

extension SqExtctrl_1__pkg on Sqctrl_1__pkg {
  int addSub(int by) {
    p('carrier/carrier.dart:32:7 SqExtctrl_1__pkg.addSub');
    return v + by;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:38:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__pkg();
  final r = s.addSub(a);
  return r;
}
