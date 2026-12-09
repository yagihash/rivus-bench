import 'package:rivus_bench_rt/rt.dart';

class Opflow_operator_receiver_field__xmod {
  int n = 0;
  int operator +(int o) {
    p('lib/lib/carrier.dart:5:16 Opflow_operator_receiver_field__xmod.+');
    return n + o;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__xmod();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opctrl_1__xmod {
  int n = 0;
  int operator +(int o) {
    p('lib/lib/carrier.dart:24:16 Opctrl_1__xmod.+');
    return n + o;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__xmod();
  o.n = a;
  final r = o + b;
  sink(r);
}

class Opflow_operator_receiver_field_string__xmod {
  String n = "";
  String operator +(String o) {
    p('lib/lib/carrier.dart:43:19 Opflow_operator_receiver_field_string__xmod.+');
    return n + o;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:49:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  final o = Opflow_operator_receiver_field_string__xmod();
  o.n = a;
  final r = o + b;
  sinkString(r);
}

class Opctrl_2__xmod {
  String n = "";
  String operator +(String o) {
    p('lib/lib/carrier.dart:62:19 Opctrl_2__xmod.+');
    return n + o;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:68:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  final o = Opctrl_2__xmod();
  o.n = a;
  final r = o + b;
  sinkString(r);
}
