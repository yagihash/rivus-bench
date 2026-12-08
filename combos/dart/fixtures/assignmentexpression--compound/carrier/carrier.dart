import 'package:rivus_bench_rt/rt.dart';

class Cpflow_operator_arg__pkg {
  int v = 0;
  Cpflow_operator_arg__pkg operator +(int by) {
    p('carrier/carrier.dart:5:37 Cpflow_operator_arg__pkg.+');
    return Cpflow_operator_arg__pkg()..v = v + by;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__pkg();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_1__pkg {
  int v = 0;
  Cpctrl_1__pkg operator +(int by) {
    p('carrier/carrier.dart:24:26 Cpctrl_1__pkg.+');
    return Cpctrl_1__pkg()..v = v + by;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__pkg();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_arg_string__pkg {
  String v = "";
  Cpflow_operator_arg_string__pkg operator +(String by) {
    p('carrier/carrier.dart:43:44 Cpflow_operator_arg_string__pkg.+');
    return Cpflow_operator_arg_string__pkg()..v = v + by;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:49:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__pkg();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

class Cpctrl_2__pkg {
  String v = "";
  Cpctrl_2__pkg operator +(String by) {
    p('carrier/carrier.dart:62:26 Cpctrl_2__pkg.+');
    return Cpctrl_2__pkg()..v = v + by;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:68:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__pkg();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}
