import 'package:rivus_bench_rt/rt.dart';

mixin Passflow_mixin_method_arg__xmod {
  int pass(int x) {
    p('lib/lib/carrier.dart:4:7 Passflow_mixin_method_arg__xmod.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg__xmod with Passflow_mixin_method_arg__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Hostflow_mixin_method_arg__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Passctrl_1__xmod {
  int pass(int x) {
    p('lib/lib/carrier.dart:21:7 Passctrl_1__xmod.pass');
    return x;
  }
}
class Hostctrl_1__xmod with Passctrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:28:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Hostctrl_1__xmod();
  final r = h.pass(a);
  sink(r);
}

mixin Passflow_mixin_method_arg_string__xmod {
  String pass(String x) {
    p('lib/lib/carrier.dart:38:10 Passflow_mixin_method_arg_string__xmod.pass');
    return x;
  }
}
class Hostflow_mixin_method_arg_string__xmod with Passflow_mixin_method_arg_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:45:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Hostflow_mixin_method_arg_string__xmod();
  final r = h.pass(a);
  sinkString(r);
}

mixin Passctrl_2__xmod {
  String pass(String x) {
    p('lib/lib/carrier.dart:55:10 Passctrl_2__xmod.pass');
    return x;
  }
}
class Hostctrl_2__xmod with Passctrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:62:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Hostctrl_2__xmod();
  final r = h.pass(a);
  sinkString(r);
}
