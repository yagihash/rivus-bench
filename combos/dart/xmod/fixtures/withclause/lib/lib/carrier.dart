import 'package:rivus_bench_rt/rt.dart';

mixin Wmflow_mixin_super_arg__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:4:7 Wmflow_mixin_super_arg__xmod.pass');
    return v;
  }
}

class Whflow_mixin_super_arg__xmod with Wmflow_mixin_super_arg__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Whflow_mixin_super_arg__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Wmctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:22:7 Wmctrl_1__xmod.pass');
    return v;
  }
}

class Whctrl_1__xmod with Wmctrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Whctrl_1__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Wmflow_mixin_super_arg_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:40:10 Wmflow_mixin_super_arg_string__xmod.pass');
    return v;
  }
}

class Whflow_mixin_super_arg_string__xmod with Wmflow_mixin_super_arg_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:48:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Whflow_mixin_super_arg_string__xmod();
  final r = h.pass(a);
  sinkString(r);
}

mixin Wmctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:58:10 Wmctrl_2__xmod.pass');
    return v;
  }
}

class Whctrl_2__xmod with Wmctrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:66:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Whctrl_2__xmod();
  final r = h.pass(a);
  sinkString(r);
}
