import 'package:rivus_bench_rt/rt.dart';

class Slotflow_body_field_write_read__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:5:7 Slotflow_body_field_write_read__pkg.take');
    return s;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__pkg();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:23:7 Slotctrl_1__pkg.take');
    return s;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__pkg();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read_string__pkg {
  String s = "";
  String take() {
    p('carrier/carrier.dart:41:10 Slotflow_body_field_write_read_string__pkg.take');
    return s;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:47:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__pkg();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotctrl_2__pkg {
  String s = "";
  String take() {
    p('carrier/carrier.dart:59:10 Slotctrl_2__pkg.take');
    return s;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:65:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__pkg();
  o.s = a;
  final r = o.take();
  sinkString(r);
}
