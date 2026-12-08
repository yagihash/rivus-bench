import 'package:rivus_bench_rt/rt.dart';

class Heldflow_class_method_arg__pkg {
  int give(int v) {
    p('carrier/carrier.dart:4:7 Heldflow_class_method_arg__pkg.give');
    return v;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__pkg();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1__pkg {
  int give(int v) {
    p('carrier/carrier.dart:20:7 Heldctrl_1__pkg.give');
    return v;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:26:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__pkg();
  final r = h.give(a);
  sink(r);
}

class Heldflow_class_method_arg_string__pkg {
  String give(String v) {
    p('carrier/carrier.dart:36:10 Heldflow_class_method_arg_string__pkg.give');
    return v;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__pkg();
  final r = h.give(a);
  sinkString(r);
}

class Heldctrl_2__pkg {
  String give(String v) {
    p('carrier/carrier.dart:52:10 Heldctrl_2__pkg.give');
    return v;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:58:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__pkg();
  final r = h.give(a);
  sinkString(r);
}
