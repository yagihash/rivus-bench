import 'package:rivus_bench_rt/rt.dart';

class Upflow_extends_inherited_field__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:5:7 Upflow_extends_inherited_field__pkg.take');
    return s;
  }
}
class Downflow_extends_inherited_field__pkg extends Upflow_extends_inherited_field__pkg {}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Downflow_extends_inherited_field__pkg();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Upctrl_1__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:24:7 Upctrl_1__pkg.take');
    return s;
  }
}
class Downctrl_1__pkg extends Upctrl_1__pkg {}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:31:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Downctrl_1__pkg();
  o.s = a;
  final r = o.take();
  sink(r);
}
