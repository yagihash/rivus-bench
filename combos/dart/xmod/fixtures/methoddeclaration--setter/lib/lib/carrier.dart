import 'package:rivus_bench_rt/rt.dart';

class Stflow_setter_arg_field__xmod {
  int _s = 0;
  set s(int v) {
    p('lib/lib/carrier.dart:5:7 Stflow_setter_arg_field__xmod.s=');
    _s = v;
  }
  int get s {
    p('lib/lib/carrier.dart:9:11 Stflow_setter_arg_field__xmod.s');
    return _s;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:15:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__xmod();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stctrl_1__xmod {
  int _s = 0;
  set s(int v) {
    p('lib/lib/carrier.dart:27:7 Stctrl_1__xmod.s=');
    _s = v;
  }
  int get s {
    p('lib/lib/carrier.dart:31:11 Stctrl_1__xmod.s');
    return _s;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:37:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__xmod();
  o.s = a;
  final r = o.s;
  sink(r);
}

class Stflow_setter_arg_field_string__xmod {
  String _s = "";
  set s(String v) {
    p('lib/lib/carrier.dart:49:7 Stflow_setter_arg_field_string__xmod.s=');
    _s = v;
  }
  String get s {
    p('lib/lib/carrier.dart:53:14 Stflow_setter_arg_field_string__xmod.s');
    return _s;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:59:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Stflow_setter_arg_field_string__xmod();
  o.s = a;
  final r = o.s;
  sinkString(r);
}

class Stctrl_2__xmod {
  String _s = "";
  set s(String v) {
    p('lib/lib/carrier.dart:71:7 Stctrl_2__xmod.s=');
    _s = v;
  }
  String get s {
    p('lib/lib/carrier.dart:75:14 Stctrl_2__xmod.s');
    return _s;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:81:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Stctrl_2__xmod();
  o.s = a;
  final r = o.s;
  sinkString(r);
}
