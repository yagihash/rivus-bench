import 'package:rivus_bench_rt/rt.dart';

class Boflow_mixin_on__pkg {
  int core(int v) {
    p('carrier/carrier.dart:4:7 Boflow_mixin_on__pkg.core');
    return v;
  }
}

mixin Rcflow_mixin_on__pkg on Boflow_mixin_on__pkg {
  int reach(int v) {
    p('carrier/carrier.dart:11:7 Rcflow_mixin_on__pkg.reach');
    return core(v);
  }
}

class Hoflow_mixin_on__pkg extends Boflow_mixin_on__pkg with Rcflow_mixin_on__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Hoflow_mixin_on__pkg();
  final r = h.reach(a);
  sink(r);
}

class Boctrl_1__pkg {
  int core(int v) {
    p('carrier/carrier.dart:29:7 Boctrl_1__pkg.core');
    return v;
  }
}

mixin Rcctrl_1__pkg on Boctrl_1__pkg {
  int reach(int v) {
    p('carrier/carrier.dart:36:7 Rcctrl_1__pkg.reach');
    return core(v);
  }
}

class Hoctrl_1__pkg extends Boctrl_1__pkg with Rcctrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:44:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Hoctrl_1__pkg();
  final r = h.reach(a);
  sink(r);
}
