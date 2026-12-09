import 'package:rivus_bench_rt/rt.dart';

class Bqflow_extension_on_sub_method_arg__xmod {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__xmod extends Bqflow_extension_on_sub_method_arg__xmod {}

extension SqExtflow_extension_on_sub_method_arg__xmod on Sqflow_extension_on_sub_method_arg__xmod {
  int addSub(int by) {
    p('lib/lib/carrier.dart:10:7 SqExtflow_extension_on_sub_method_arg__xmod.addSub');
    return v + by;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__xmod();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__xmod {
  int v = 0;
}

class Sqctrl_1__xmod extends Bqctrl_1__xmod {}

extension SqExtctrl_1__xmod on Sqctrl_1__xmod {
  int addSub(int by) {
    p('lib/lib/carrier.dart:32:7 SqExtctrl_1__xmod.addSub');
    return v + by;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:38:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__xmod();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg_string__xmod {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__xmod extends Bqflow_extension_on_sub_method_arg_string__xmod {}

extension SqExtflow_extension_on_sub_method_arg_string__xmod on Sqflow_extension_on_sub_method_arg_string__xmod {
  String addSub(String by) {
    p('lib/lib/carrier.dart:54:10 SqExtflow_extension_on_sub_method_arg_string__xmod.addSub');
    return v + by;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:60:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__xmod();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqctrl_2__xmod {
  String v = "";
}

class Sqctrl_2__xmod extends Bqctrl_2__xmod {}

extension SqExtctrl_2__xmod on Sqctrl_2__xmod {
  String addSub(String by) {
    p('lib/lib/carrier.dart:76:10 SqExtctrl_2__xmod.addSub');
    return v + by;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:82:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__xmod();
  final r = s.addSub(a);
  sinkString(r);
}
