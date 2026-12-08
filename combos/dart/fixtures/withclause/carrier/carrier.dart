import 'package:rivus_bench_rt/rt.dart';

mixin Wmflow_mixin_super_arg__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:4:7 Wmflow_mixin_super_arg__pkg.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__pkg with Wmflow_mixin_super_arg__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__pkg();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__pkg {
  int pass(int v) {
    p('carrier/carrier.dart:22:7 Wmctrl_1__pkg.pass');
    return v;
  }
}

class Whctrl_1__pkg with Wmctrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__pkg();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg_string__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:40:10 Wmflow_mixin_super_arg_string__pkg.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__pkg with Wmflow_mixin_super_arg_string__pkg {}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:48:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__pkg();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmctrl_2__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:58:10 Wmctrl_2__pkg.pass');
    return v;
  }
}

class Whctrl_2__pkg with Wmctrl_2__pkg {}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:66:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__pkg();
  final r = h.pass(a);
  sinkString(r);
}
