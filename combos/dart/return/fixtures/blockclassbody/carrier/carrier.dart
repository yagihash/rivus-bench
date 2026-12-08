import 'package:rivus_bench_rt/rt.dart';

class Slotflow_body_field_write_read__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:5:7 Slotflow_body_field_write_read__pkg.take');
    return s;
  }
}

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final o = Slotflow_body_field_write_read__pkg();
  o.s = a;
  final r = o.take();
  return r;
}

class Slotctrl_1__pkg {
  int s = 0;
  int take() {
    p('carrier/carrier.dart:23:7 Slotctrl_1__pkg.take');
    return s;
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:29:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Slotctrl_1__pkg();
  o.s = a;
  final r = o.take();
  return r;
}
