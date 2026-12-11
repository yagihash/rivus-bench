import 'package:rivus_bench_rt/rt.dart';

mixin Fiflow_mixin_twice__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Fiflow_mixin_twice__pkg.pass');
    return v;
  }
}

mixin Seflow_mixin_twice__pkg on Fiflow_mixin_twice__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:11:7 Seflow_mixin_twice__pkg.pass');
    return super.pass(v);
  }
}

class Htflow_mixin_twice__pkg with Fiflow_mixin_twice__pkg, Seflow_mixin_twice__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Htflow_mixin_twice__pkg();
  final r = h.pass(a);
  sink(r);
}

mixin Fictrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:29:7 Fictrl_1__pkg.pass');
    return v;
  }
}

mixin Sectrl_1__pkg on Fictrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:36:7 Sectrl_1__pkg.pass');
    return super.pass(v);
  }
}

class Htctrl_1__pkg with Fictrl_1__pkg, Sectrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:44:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Htctrl_1__pkg();
  final r = h.pass(a);
  sink(r);
}
