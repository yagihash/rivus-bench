import 'package:rivus_bench_rt/rt.dart';

class Bsflow_mixin_on_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Bsflow_mixin_on_super_arg__pkg.pass');
    return v;
  }
}

mixin Moflow_mixin_on_super_arg__pkg on Bsflow_mixin_on_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:11:7 Moflow_mixin_on_super_arg__pkg.pass');
    return super.pass(v);
  }
}

class Hsflow_mixin_on_super_arg__pkg extends Bsflow_mixin_on_super_arg__pkg with Moflow_mixin_on_super_arg__pkg {}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:19:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Hsflow_mixin_on_super_arg__pkg();
  final r = h.pass(a);
  return r;
}

class Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:29:7 Bsctrl_1__pkg.pass');
    return v;
  }
}

mixin Moctrl_1__pkg on Bsctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:36:7 Moctrl_1__pkg.pass');
    return super.pass(v);
  }
}

class Hsctrl_1__pkg extends Bsctrl_1__pkg with Moctrl_1__pkg {}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:44:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Hsctrl_1__pkg();
  final r = h.pass(a);
  return r;
}
