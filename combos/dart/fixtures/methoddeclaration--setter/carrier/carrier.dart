import 'package:rivus_bench_rt/rt.dart';

class Stflow_setter_arg_field__pkg {
  int _s = 0;
  set s(int v) {
    p('carrier/carrier.dart:5:7 Stflow_setter_arg_field__pkg.s=');
    _s = v;
  }
  int get s {
    p('carrier/carrier.dart:9:11 Stflow_setter_arg_field__pkg.s');
    return _s;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__pkg();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1__pkg {
  int _s = 0;
  set s(int v) {
    p('carrier/carrier.dart:27:7 Stctrl_1__pkg.s=');
    _s = v;
  }
  int get s {
    p('carrier/carrier.dart:31:11 Stctrl_1__pkg.s');
    return _s;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:37:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__pkg();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stflow_setter_arg_field_string__pkg {
  String _s = "";
  set s(String v) {
    p('carrier/carrier.dart:49:7 Stflow_setter_arg_field_string__pkg.s=');
    _s = v;
  }
  String get s {
    p('carrier/carrier.dart:53:14 Stflow_setter_arg_field_string__pkg.s');
    return _s;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:59:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__pkg();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stctrl_2__pkg {
  String _s = "";
  set s(String v) {
    p('carrier/carrier.dart:71:7 Stctrl_2__pkg.s=');
    _s = v;
  }
  String get s {
    p('carrier/carrier.dart:75:14 Stctrl_2__pkg.s');
    return _s;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:81:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__pkg();
  o.s = a;
  final r = o.s;
  sinkString(r);
}
