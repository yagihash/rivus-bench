import 'package:rivus_bench_rt/rt.dart';

class Bqflow_extension_on_sub_method_arg__pkg {
  int v = 0;
}

class Sqflow_extension_on_sub_method_arg__pkg extends Bqflow_extension_on_sub_method_arg__pkg {}

extension SqExtflow_extension_on_sub_method_arg__pkg on Sqflow_extension_on_sub_method_arg__pkg {
  int addSub(int by) {
    p('carrier/carrier.dart:10:7 SqExtflow_extension_on_sub_method_arg__pkg.addSub');
    return v + by;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final s = Sqflow_extension_on_sub_method_arg__pkg();
  final r = s.addSub(a);
  sink(r);
}

class Bqctrl_1__pkg {
  int v = 0;
}

class Sqctrl_1__pkg extends Bqctrl_1__pkg {}

extension SqExtctrl_1__pkg on Sqctrl_1__pkg {
  int addSub(int by) {
    p('carrier/carrier.dart:32:7 SqExtctrl_1__pkg.addSub');
    return v + by;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:38:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final s = Sqctrl_1__pkg();
  final r = s.addSub(a);
  sink(r);
}

class Bqflow_extension_on_sub_method_arg_string__pkg {
  String v = "";
}

class Sqflow_extension_on_sub_method_arg_string__pkg extends Bqflow_extension_on_sub_method_arg_string__pkg {}

extension SqExtflow_extension_on_sub_method_arg_string__pkg on Sqflow_extension_on_sub_method_arg_string__pkg {
  String addSub(String by) {
    p('carrier/carrier.dart:54:10 SqExtflow_extension_on_sub_method_arg_string__pkg.addSub');
    return v + by;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:60:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final s = Sqflow_extension_on_sub_method_arg_string__pkg();
  final r = s.addSub(a);
  sinkString(r);
}

class Bqctrl_2__pkg {
  String v = "";
}

class Sqctrl_2__pkg extends Bqctrl_2__pkg {}

extension SqExtctrl_2__pkg on Sqctrl_2__pkg {
  String addSub(String by) {
    p('carrier/carrier.dart:76:10 SqExtctrl_2__pkg.addSub');
    return v + by;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:82:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final s = Sqctrl_2__pkg();
  final r = s.addSub(a);
  sinkString(r);
}
