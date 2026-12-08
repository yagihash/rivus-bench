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

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__pkg();
  final r = h.pass(a);
  sink(r);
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

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__pkg();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg_string__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:50:10 Bsflow_alias_mixin_super_arg_string__pkg.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__pkg on Bsflow_alias_mixin_super_arg_string__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:56:10 Mxflow_alias_mixin_super_arg_string__pkg.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__pkg = Bsflow_alias_mixin_super_arg_string__pkg with Mxflow_alias_mixin_super_arg_string__pkg;

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__pkg();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:73:10 Bsctrl_2__pkg.pass');
    return v;
  }
}
mixin Mxctrl_2__pkg on Bsctrl_2__pkg {
  String pass(String v) {
    p('carrier/carrier.dart:79:10 Mxctrl_2__pkg.pass');
    return super.pass(v);
  }
}
class ABctrl_2__pkg = Bsctrl_2__pkg with Mxctrl_2__pkg;

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:86:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__pkg();
  final r = h.pass(a);
  sinkString(r);
}
