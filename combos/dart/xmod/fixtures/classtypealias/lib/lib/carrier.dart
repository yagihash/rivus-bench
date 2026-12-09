import 'package:rivus_bench_rt/rt.dart';

class Bsflow_alias_mixin_super_arg__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:4:7 Bsflow_alias_mixin_super_arg__xmod.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg__xmod on Bsflow_alias_mixin_super_arg__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:10:7 Mxflow_alias_mixin_super_arg__xmod.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg__xmod = Bsflow_alias_mixin_super_arg__xmod with Mxflow_alias_mixin_super_arg__xmod;

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__xmod();
  final r = h.pass(a);
  sink(r);
}

class Bsctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:27:7 Bsctrl_1__xmod.pass');
    return v;
  }
}
mixin Mxctrl_1__xmod on Bsctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:33:7 Mxctrl_1__xmod.pass');
    return super.pass(v);
  }
}
class ABctrl_1__xmod = Bsctrl_1__xmod with Mxctrl_1__xmod;

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__xmod();
  final r = h.pass(a);
  sink(r);
}

class Bsflow_alias_mixin_super_arg_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:50:10 Bsflow_alias_mixin_super_arg_string__xmod.pass');
    return v;
  }
}
mixin Mxflow_alias_mixin_super_arg_string__xmod on Bsflow_alias_mixin_super_arg_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:56:10 Mxflow_alias_mixin_super_arg_string__xmod.pass');
    return super.pass(v);
  }
}
class ABflow_alias_mixin_super_arg_string__xmod = Bsflow_alias_mixin_super_arg_string__xmod with Mxflow_alias_mixin_super_arg_string__xmod;

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = ABflow_alias_mixin_super_arg_string__xmod();
  final r = h.pass(a);
  sinkString(r);
}

class Bsctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:73:10 Bsctrl_2__xmod.pass');
    return v;
  }
}
mixin Mxctrl_2__xmod on Bsctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:79:10 Mxctrl_2__xmod.pass');
    return super.pass(v);
  }
}
class ABctrl_2__xmod = Bsctrl_2__xmod with Mxctrl_2__xmod;

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:86:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = ABctrl_2__xmod();
  final r = h.pass(a);
  sinkString(r);
}
