import 'package:rivus_bench_rt/rt.dart';

class Tagflow_to_string__xmod {
  final int n;
  Tagflow_to_string__xmod(this.n);
  @override
  String toString() {
    p('lib/lib/carrier.dart:7:10 Tagflow_to_string__xmod.toString');
    return 'tag$n';
  }
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__xmod(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagctrl_1__xmod {
  final int n;
  Tagctrl_1__xmod(this.n);
  @override
  String toString() {
    p('lib/lib/carrier.dart:28:10 Tagctrl_1__xmod.toString');
    return 'tag$n';
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:34:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__xmod(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  sink(r);
}

class Tagflow_to_string_string__xmod {
  final String n;
  Tagflow_to_string_string__xmod(this.n);
  @override
  String toString() {
    p('lib/lib/carrier.dart:49:10 Tagflow_to_string_string__xmod.toString');
    return 'tag$n';
  }
}

void ctxXmodSI(String ctxSrc) {
  p('lib/lib/carrier.dart:55:6 ctxXmodSI');
  final a = ctxSrc;
  final u = "c20";
  final o = Tagflow_to_string_string__xmod(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}

class Tagctrl_2__xmod {
  final String n;
  Tagctrl_2__xmod(this.n);
  @override
  String toString() {
    p('lib/lib/carrier.dart:70:10 Tagctrl_2__xmod.toString');
    return 'tag$n';
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:76:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final o = Tagctrl_2__xmod(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as String;
  sinkString(r);
}
