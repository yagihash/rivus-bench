import 'package:rivus_bench_rt/rt.dart';

class Bsflow_alias_mixin_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Bsflow_alias_mixin_super_arg__pkg.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__pkg on Bsflow_alias_mixin_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:10:7 Mxflow_alias_mixin_super_arg__pkg.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__pkg = Bsflow_alias_mixin_super_arg__pkg with Mxflow_alias_mixin_super_arg__pkg;

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:17:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__pkg();
  final r = h.pass(a);
  return r;
}

class Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:27:7 Bsctrl_1__pkg.pass');
    return v;
  }
}
mixin Mxctrl_1__pkg on Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:33:7 Mxctrl_1__pkg.pass');
    return super.pass(v);
  }
}
class ABctrl_1__pkg = Bsctrl_1__pkg with Mxctrl_1__pkg;

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:40:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__pkg();
  final r = h.pass(a);
  return r;
}
