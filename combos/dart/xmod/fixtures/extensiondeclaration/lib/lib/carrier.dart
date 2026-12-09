import 'package:rivus_bench_rt/rt.dart';

class Bxflow_extension_method_arg__xmod {
  int v = 0;
}

extension BxExtflow_extension_method_arg__xmod on Bxflow_extension_method_arg__xmod {
  int add(int by) {
    p('lib/lib/carrier.dart:8:7 BxExtflow_extension_method_arg__xmod.add');
    return v + by;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:14:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_extension_method_arg__xmod();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_1__xmod {
  int v = 0;
}

extension BxExtctrl_1__xmod on Bxctrl_1__xmod {
  int add(int by) {
    p('lib/lib/carrier.dart:28:7 BxExtctrl_1__xmod.add');
    return v + by;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__xmod();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg_string__xmod {
  String v = "";
}

extension BxExtflow_extension_method_arg_string__xmod on Bxflow_extension_method_arg_string__xmod {
  String add(String by) {
    p('lib/lib/carrier.dart:48:10 BxExtflow_extension_method_arg_string__xmod.add');
    return v + by;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:54:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_extension_method_arg_string__xmod();
  final r = b.add(a);
  sinkString(r);
}

class Bxctrl_2__xmod {
  String v = "";
}

extension BxExtctrl_2__xmod on Bxctrl_2__xmod {
  String add(String by) {
    p('lib/lib/carrier.dart:68:10 BxExtctrl_2__xmod.add');
    return v + by;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:74:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__xmod();
  final r = b.add(a);
  sinkString(r);
}
