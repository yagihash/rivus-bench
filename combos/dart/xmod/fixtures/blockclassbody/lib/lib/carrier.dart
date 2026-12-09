import 'package:rivus_bench_rt/rt.dart';

class Slotflow_body_field_write_read__xmod {
  int s = 0;
  int take() {
    p('lib/lib/carrier.dart:5:7 Slotflow_body_field_write_read__xmod.take');
    return s;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:11:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__xmod();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotctrl_1__xmod {
  int s = 0;
  int take() {
    p('lib/lib/carrier.dart:23:7 Slotctrl_1__xmod.take');
    return s;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__xmod();
  o.s = a;
  final r = o.take();
  sink(r);
}

class Slotflow_body_field_write_read_string__xmod {
  String s = "";
  String take() {
    p('lib/lib/carrier.dart:41:10 Slotflow_body_field_write_read_string__xmod.take');
    return s;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:47:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final o = Slotflow_body_field_write_read_string__xmod();
  o.s = a;
  final r = o.take();
  sinkString(r);
}

class Slotctrl_2__xmod {
  String s = "";
  String take() {
    p('lib/lib/carrier.dart:59:10 Slotctrl_2__xmod.take');
    return s;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:65:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Slotctrl_2__xmod();
  o.s = a;
  final r = o.take();
  sinkString(r);
}
