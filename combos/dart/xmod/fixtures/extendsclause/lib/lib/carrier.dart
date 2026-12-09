import 'package:rivus_bench_rt/rt.dart';

class Upflow_extends_inherited_field__xmod {
  int s = 0;
  int take() {
    p('lib/lib/carrier.dart:5:7 Upflow_extends_inherited_field__xmod.take');
    return s;
  }
}
class Downflow_extends_inherited_field__xmod extends Upflow_extends_inherited_field__xmod {}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:12:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__xmod();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__xmod {
  int s = 0;
  int take() {
    p('lib/lib/carrier.dart:24:7 Upctrl_1__xmod.take');
    return s;
  }
}
class Downctrl_1__xmod extends Upctrl_1__xmod {}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:31:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__xmod();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upflow_extends_inherited_field_string__xmod {
  String s = "";
  String take() {
    p('lib/lib/carrier.dart:43:10 Upflow_extends_inherited_field_string__xmod.take');
    return s;
  }
}
class Downflow_extends_inherited_field_string__xmod extends Upflow_extends_inherited_field_string__xmod {}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:50:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Downflow_extends_inherited_field_string__xmod();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Upctrl_2__xmod {
  String s = "";
  String take() {
    p('lib/lib/carrier.dart:62:10 Upctrl_2__xmod.take');
    return s;
  }
}
class Downctrl_2__xmod extends Upctrl_2__xmod {}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:69:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Downctrl_2__xmod();
  o.s = a;
  final r = o.take();
  sinkString(r);
}
