import 'package:rivus_bench_rt/rt.dart';

class Ixflow_store_load__xmod {
  int _v = 0;
  int operator [](int i) {
    p('lib/lib/carrier.dart:5:16 Ixflow_store_load__xmod.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('lib/lib/carrier.dart:9:17 Ixflow_store_load__xmod.[]=');
    _v = x;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final b = Ixflow_store_load__xmod();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixctrl_1__xmod {
  int _v = 0;
  int operator [](int i) {
    p('lib/lib/carrier.dart:27:16 Ixctrl_1__xmod.[]');
    return _v;
  }
  void operator []=(int i, int x) {
    p('lib/lib/carrier.dart:31:17 Ixctrl_1__xmod.[]=');
    _v = x;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final b = Ixctrl_1__xmod();
  b[0] = a;
  final r = b[1];
  sink(r);
}

class Ixflow_store_load_string__xmod {
  String _v = "";
  String operator [](int i) {
    p('lib/lib/carrier.dart:49:19 Ixflow_store_load_string__xmod.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('lib/lib/carrier.dart:53:17 Ixflow_store_load_string__xmod.[]=');
    _v = x;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final b = Ixflow_store_load_string__xmod();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}

class Ixctrl_2__xmod {
  String _v = "";
  String operator [](int i) {
    p('lib/lib/carrier.dart:71:19 Ixctrl_2__xmod.[]');
    return _v;
  }
  void operator []=(int i, String x) {
    p('lib/lib/carrier.dart:75:17 Ixctrl_2__xmod.[]=');
    _v = x;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:81:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final b = Ixctrl_2__xmod();
  b[0] = a;
  final r = b[1];
  sinkString(r);
}
