import 'package:rivus_bench_rt/rt.dart';

class Opflow_operator_receiver_field__pkg {
  int n = 0;
  int operator +(int o) {
    p('carrier/carrier.dart:5:16 Opflow_operator_receiver_field__pkg.+');
    return n + o;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__pkg();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__pkg {
  int n = 0;
  int operator +(int o) {
    p('carrier/carrier.dart:24:16 Opctrl_1__pkg.+');
    return n + o;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__pkg();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field_string__pkg {
  String n = "";
  String operator +(String o) {
    p('carrier/carrier.dart:43:19 Opflow_operator_receiver_field_string__pkg.+');
    return n + o;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:49:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__pkg();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_2__pkg {
  String n = "";
  String operator +(String o) {
    p('carrier/carrier.dart:62:19 Opctrl_2__pkg.+');
    return n + o;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:68:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__pkg();
  o.n = a;
  final r = o + b;
  sinkString(r);
}
