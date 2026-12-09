import 'package:rivus_bench_rt/rt.dart';

class Cpflow_operator_arg__xmod {
  int v = 0;
  Cpflow_operator_arg__xmod operator +(int by) {
    p('lib/lib/carrier.dart:5:38 Cpflow_operator_arg__xmod.+');
    return Cpflow_operator_arg__xmod()..v = v + by;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__xmod();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpctrl_1__xmod {
  int v = 0;
  Cpctrl_1__xmod operator +(int by) {
    p('lib/lib/carrier.dart:24:27 Cpctrl_1__xmod.+');
    return Cpctrl_1__xmod()..v = v + by;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:30:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__xmod();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

class Cpflow_operator_arg_string__xmod {
  String v = "";
  Cpflow_operator_arg_string__xmod operator +(String by) {
    p('lib/lib/carrier.dart:43:45 Cpflow_operator_arg_string__xmod.+');
    return Cpflow_operator_arg_string__xmod()..v = v + by;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:49:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c30";
  var b = Cpflow_operator_arg_string__xmod();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}

class Cpctrl_2__xmod {
  String v = "";
  Cpctrl_2__xmod operator +(String by) {
    p('lib/lib/carrier.dart:62:27 Cpctrl_2__xmod.+');
    return Cpctrl_2__xmod()..v = v + by;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:68:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  var b = Cpctrl_2__xmod();
  b.v = "c20";
  b += a;
  final r = b.v;
  sinkString(r);
}
