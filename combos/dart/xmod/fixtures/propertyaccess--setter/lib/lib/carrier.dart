import 'package:rivus_bench_rt/rt.dart';

class Bxflow_set_get__xmod {
  int _v = 0;
  int get v {
    p('lib/lib/carrier.dart:5:11 Bxflow_set_get__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:9:7 Bxflow_set_get__xmod.v');
    _v = x;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final b = Bxflow_set_get__xmod();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxctrl_1__xmod {
  int _v = 0;
  int get v {
    p('lib/lib/carrier.dart:27:11 Bxctrl_1__xmod.v');
    return _v;
  }
  set v(int x) {
    p('lib/lib/carrier.dart:31:7 Bxctrl_1__xmod.v');
    _v = x;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final b = Bxctrl_1__xmod();
  b.v = a;
  final r = b.v;
  sink(r);
}

class Bxflow_set_get_string__xmod {
  String _v = "";
  String get v {
    p('lib/lib/carrier.dart:49:14 Bxflow_set_get_string__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:53:7 Bxflow_set_get_string__xmod.v');
    _v = x;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Bxflow_set_get_string__xmod();
  b.v = a;
  final r = b.v;
  sinkString(r);
}

class Bxctrl_2__xmod {
  String _v = "";
  String get v {
    p('lib/lib/carrier.dart:71:14 Bxctrl_2__xmod.v');
    return _v;
  }
  set v(String x) {
    p('lib/lib/carrier.dart:75:7 Bxctrl_2__xmod.v');
    _v = x;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:81:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Bxctrl_2__xmod();
  b.v = a;
  final r = b.v;
  sinkString(r);
}
