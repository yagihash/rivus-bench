import 'package:rivus_bench_rt/rt.dart';

class Gtflow_getter_field_result__xmod {
  int s = 0;
  int get g {
    p('lib/lib/carrier.dart:5:11 Gtflow_getter_field_result__xmod.g');
    return s;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Gtflow_getter_field_result__xmod();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtctrl_1__xmod {
  int s = 0;
  int get g {
    p('lib/lib/carrier.dart:23:11 Gtctrl_1__xmod.g');
    return s;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Gtctrl_1__xmod();
  o.s = a;
  final r = o.g;
  sink(r);
}

class Gtflow_getter_field_result_string__xmod {
  String s = "";
  String get g {
    p('lib/lib/carrier.dart:41:14 Gtflow_getter_field_result_string__xmod.g');
    return s;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Gtflow_getter_field_result_string__xmod();
  o.s = a;
  final r = o.g;
  sinkString(r);
}

class Gtctrl_2__xmod {
  String s = "";
  String get g {
    p('lib/lib/carrier.dart:59:14 Gtctrl_2__xmod.g');
    return s;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:65:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Gtctrl_2__xmod();
  o.s = a;
  final r = o.g;
  sinkString(r);
}
