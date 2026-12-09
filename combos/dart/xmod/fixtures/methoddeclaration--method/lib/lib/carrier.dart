import 'package:rivus_bench_rt/rt.dart';

class Mtflow_method_arg_result__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:4:7 Mtflow_method_arg_result__xmod.pass');
    return v;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Mtflow_method_arg_result__xmod();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1__xmod {
  int pass(int v) {
    p('lib/lib/carrier.dart:20:7 Mtctrl_1__xmod.pass');
    return v;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:26:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Mtctrl_1__xmod();
  final r = o.pass(a);
  sink(r);
}

class Mtflow_method_arg_result_string__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:36:10 Mtflow_method_arg_result_string__xmod.pass');
    return v;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Mtflow_method_arg_result_string__xmod();
  final r = o.pass(a);
  sinkString(r);
}

class Mtctrl_2__xmod {
  String pass(String v) {
    p('lib/lib/carrier.dart:52:10 Mtctrl_2__xmod.pass');
    return v;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:58:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Mtctrl_2__xmod();
  final r = o.pass(a);
  sinkString(r);
}
