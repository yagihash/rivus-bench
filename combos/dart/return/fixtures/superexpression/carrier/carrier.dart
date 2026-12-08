import 'package:rivus_bench_rt/rt.dart';

class Upflow_super_method_arg__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:4:7 Upflow_super_method_arg__pkg.pass');
    return x;
  }
}
class Downflow_super_method_arg__pkg extends Upflow_super_method_arg__pkg {
  @override
  int pass(int x) {
    p('carrier/carrier.dart:11:7 Downflow_super_method_arg__pkg.pass');
    return super.pass(x);
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:17:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_super_method_arg__pkg();
  final r = o.pass(a);
  return r;
}

class Upctrl_1__pkg {
  int pass(int x) {
    p('carrier/carrier.dart:27:7 Upctrl_1__pkg.pass');
    return x;
  }
}
class Downctrl_1__pkg extends Upctrl_1__pkg {
  @override
  int pass(int x) {
    p('carrier/carrier.dart:34:7 Downctrl_1__pkg.pass');
    return super.pass(x);
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:40:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__pkg();
  final r = o.pass(a);
  return r;
}
