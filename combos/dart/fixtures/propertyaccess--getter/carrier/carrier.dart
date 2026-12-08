import 'package:rivus_bench_rt/rt.dart';

class Gxflow_getter_field__pkg {
  final int _v;
  Gxflow_getter_field__pkg(this._v);
  int get v {
    p('carrier/carrier.dart:6:11 Gxflow_getter_field__pkg.v');
    return _v;
  }
  int get w {
    p('carrier/carrier.dart:10:11 Gxflow_getter_field__pkg.w');
    return _v + _v;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__pkg(a).v;
  final y = Gxflow_getter_field__pkg(b).w;
  sink(x + y);
}

class Gxctrl_1__pkg {
  final int _v;
  Gxctrl_1__pkg(this._v);
  int get v {
    p('carrier/carrier.dart:29:11 Gxctrl_1__pkg.v');
    return _v;
  }
  int get w {
    p('carrier/carrier.dart:33:11 Gxctrl_1__pkg.w');
    return _v + _v;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__pkg(a).v;
  final y = Gxctrl_1__pkg(b).w;
  sink(x + y);
}

class Gxflow_getter_field_string__pkg {
  final String _v;
  Gxflow_getter_field_string__pkg(this._v);
  String get v {
    p('carrier/carrier.dart:52:14 Gxflow_getter_field_string__pkg.v');
    return _v;
  }
  String get w {
    p('carrier/carrier.dart:56:14 Gxflow_getter_field_string__pkg.w');
    return _v + _v;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:62:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final x = Gxflow_getter_field_string__pkg(a).v;
  final y = Gxflow_getter_field_string__pkg(b).w;
  sinkString(x + y);
}

class Gxctrl_2__pkg {
  final String _v;
  Gxctrl_2__pkg(this._v);
  String get v {
    p('carrier/carrier.dart:75:14 Gxctrl_2__pkg.v');
    return _v;
  }
  String get w {
    p('carrier/carrier.dart:79:14 Gxctrl_2__pkg.w');
    return _v + _v;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:85:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final x = Gxctrl_2__pkg(a).v;
  final y = Gxctrl_2__pkg(b).w;
  sinkString(x + y);
}
