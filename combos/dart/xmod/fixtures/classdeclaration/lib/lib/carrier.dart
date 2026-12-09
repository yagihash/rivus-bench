import 'package:rivus_bench_rt/rt.dart';

class Heldflow_class_method_arg__xmod {
  int give(int v) {
    p('lib/lib/carrier.dart:4:7 Heldflow_class_method_arg__xmod.give');
    return v;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final h = Heldflow_class_method_arg__xmod();
  final r = h.give(a);
  sink(r);
}

class Heldctrl_1__xmod {
  int give(int v) {
    p('lib/lib/carrier.dart:20:7 Heldctrl_1__xmod.give');
    return v;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:26:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final h = Heldctrl_1__xmod();
  final r = h.give(a);
  sink(r);
}

class Heldflow_class_method_arg_string__xmod {
  String give(String v) {
    p('lib/lib/carrier.dart:36:10 Heldflow_class_method_arg_string__xmod.give');
    return v;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final h = Heldflow_class_method_arg_string__xmod();
  final r = h.give(a);
  sinkString(r);
}

class Heldctrl_2__xmod {
  String give(String v) {
    p('lib/lib/carrier.dart:52:10 Heldctrl_2__xmod.give');
    return v;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:58:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final h = Heldctrl_2__xmod();
  final r = h.give(a);
  sinkString(r);
}
