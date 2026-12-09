import 'package:rivus_bench_rt/rt.dart';

class Gxflow_getter_field__xmod {
  final int _v;
  Gxflow_getter_field__xmod(this._v);
  int get v {
    p('lib/lib/carrier.dart:6:11 Gxflow_getter_field__xmod.v');
    return _v;
  }
  int get w {
    p('lib/lib/carrier.dart:10:11 Gxflow_getter_field__xmod.w');
    return _v + _v;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__xmod(a).v;
  final y = Gxflow_getter_field__xmod(b).w;
  sink(x + y);
}

class Gxctrl_1__xmod {
  final int _v;
  Gxctrl_1__xmod(this._v);
  int get v {
    p('lib/lib/carrier.dart:29:11 Gxctrl_1__xmod.v');
    return _v;
  }
  int get w {
    p('lib/lib/carrier.dart:33:11 Gxctrl_1__xmod.w');
    return _v + _v;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__xmod(a).v;
  final y = Gxctrl_1__xmod(b).w;
  sink(x + y);
}

class Gxflow_getter_field_string__xmod {
  final String _v;
  Gxflow_getter_field_string__xmod(this._v);
  String get v {
    p('lib/lib/carrier.dart:52:14 Gxflow_getter_field_string__xmod.v');
    return _v;
  }
  String get w {
    p('lib/lib/carrier.dart:56:14 Gxflow_getter_field_string__xmod.w');
    return _v + _v;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:62:6 ctxXmodSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__xmod(a).v;
  final y = Gxflow_getter_field_string__xmod(b).w;
  sinkString(x + y);
}

class Gxctrl_2__xmod {
  final String _v;
  Gxctrl_2__xmod(this._v);
  String get v {
    p('lib/lib/carrier.dart:75:14 Gxctrl_2__xmod.v');
    return _v;
  }
  String get w {
    p('lib/lib/carrier.dart:79:14 Gxctrl_2__xmod.w');
    return _v + _v;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:85:6 ctxXmodSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__xmod(a).v;
  final y = Gxctrl_2__xmod(b).w;
  sinkString(x + y);
}
