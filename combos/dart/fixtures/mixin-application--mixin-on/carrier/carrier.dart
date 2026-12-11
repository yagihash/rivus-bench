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

class Boflow_mixin_on_string__pkg {
  String core(String v) {
    p('carrier/carrier.dart:54:10 Boflow_mixin_on_string__pkg.core');
    return v;
  }
}

mixin Rcflow_mixin_on_string__pkg on Boflow_mixin_on_string__pkg {
  String reach(String v) {
    p('carrier/carrier.dart:61:10 Rcflow_mixin_on_string__pkg.reach');
    return core(v);
  }
}

class Hoflow_mixin_on_string__pkg extends Boflow_mixin_on_string__pkg with Rcflow_mixin_on_string__pkg {}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:69:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hoflow_mixin_on_string__pkg();
  final r = h.reach(a);
  sinkString(r);
}

class Boctrl_2__pkg {
  String core(String v) {
    p('carrier/carrier.dart:79:10 Boctrl_2__pkg.core');
    return v;
  }
}

mixin Rcctrl_2__pkg on Boctrl_2__pkg {
  String reach(String v) {
    p('carrier/carrier.dart:86:10 Rcctrl_2__pkg.reach');
    return core(v);
  }
}

class Hoctrl_2__pkg extends Boctrl_2__pkg with Rcctrl_2__pkg {}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:94:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hoctrl_2__pkg();
  final r = h.reach(a);
  sinkString(r);
}
