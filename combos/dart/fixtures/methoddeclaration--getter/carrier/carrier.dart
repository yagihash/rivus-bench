import 'package:rivus_bench_rt/rt.dart';

class Gtflow_getter_field_result__pkg {
  int s = 0;
  int get g {
    p('carrier/carrier.dart:5:11 Gtflow_getter_field_result__pkg.g');
    return s;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__pkg();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_1__pkg {
  int s = 0;
  int get g {
    p('carrier/carrier.dart:23:11 Gtctrl_1__pkg.g');
    return s;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__pkg();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtflow_getter_field_result_string__pkg {
  String s = "";
  String get g {
    p('carrier/carrier.dart:41:14 Gtflow_getter_field_result_string__pkg.g');
    return s;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__pkg();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

class Gtctrl_2__pkg {
  String s = "";
  String get g {
    p('carrier/carrier.dart:59:14 Gtctrl_2__pkg.g');
    return s;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:65:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__pkg();
  o.s = a;
  final r = o.g;
  sinkString(r);
}
