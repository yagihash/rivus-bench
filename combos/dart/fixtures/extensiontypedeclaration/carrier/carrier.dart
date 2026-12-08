import 'package:rivus_bench_rt/rt.dart';

extension type Mtflow_extension_type_arg__pkg(int n) implements int {
  int doubled() {
    p('carrier/carrier.dart:4:7 Mtflow_extension_type_arg__pkg.doubled');
    return n + n;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__pkg(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__pkg(int n) implements int {
  int doubled() {
    p('carrier/carrier.dart:20:7 Mtctrl_1__pkg.doubled');
    return n + n;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:26:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__pkg(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg_string__pkg(String n) implements String {
  String doubled() {
    p('carrier/carrier.dart:36:10 Mtflow_extension_type_arg_string__pkg.doubled');
    return n + n;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__pkg(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_2__pkg(String n) implements String {
  String doubled() {
    p('carrier/carrier.dart:52:10 Mtctrl_2__pkg.doubled');
    return n + n;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:58:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__pkg(a);
  final r = m.doubled();
  sinkString(r);
}
