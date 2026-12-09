import 'package:rivus_bench_rt/rt.dart';

extension type Mtflow_extension_type_arg__xmod(int n) implements int {
  int doubled() {
    p('lib/lib/carrier.dart:4:7 Mtflow_extension_type_arg__xmod.doubled');
    return n + n;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:10:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__xmod(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_1__xmod(int n) implements int {
  int doubled() {
    p('lib/lib/carrier.dart:20:7 Mtctrl_1__xmod.doubled');
    return n + n;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:26:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__xmod(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg_string__xmod(String n) implements String {
  String doubled() {
    p('lib/lib/carrier.dart:36:10 Mtflow_extension_type_arg_string__xmod.doubled');
    return n + n;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final m = Mtflow_extension_type_arg_string__xmod(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_2__xmod(String n) implements String {
  String doubled() {
    p('lib/lib/carrier.dart:52:10 Mtctrl_2__xmod.doubled');
    return n + n;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:58:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final m = Mtctrl_2__xmod(a);
  final r = m.doubled();
  sinkString(r);
}
