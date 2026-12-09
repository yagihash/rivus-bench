import 'package:rivus_bench_rt/rt.dart';

enum Lvflow_enum_method_arg__xmod {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__xmod(this.rank);

  final int rank;

  int bump(int by) {
    p('lib/lib/carrier.dart:11:7 Lvflow_enum_method_arg__xmod.bump');
    return rank + by;
  }
}

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:17:6 ctxXmodE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__xmod.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__xmod {
  low(0),
  high(-5);

  const Lvctrl_1__xmod(this.rank);

  final int rank;

  int bump(int by) {
    p('lib/lib/carrier.dart:34:7 Lvctrl_1__xmod.bump');
    return rank + by;
  }
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:40:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__xmod.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg_string__xmod {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__xmod(this.rank);

  final String rank;

  String bump(String by) {
    p('lib/lib/carrier.dart:57:10 Lvflow_enum_method_arg_string__xmod.bump');
    return rank + by;
  }
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:63:6 ctxXmodSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__xmod.low;
  final r = l.bump(a);
  sinkString(r);
}

enum Lvctrl_2__xmod {
  low(""),
  high("mark");

  const Lvctrl_2__xmod(this.rank);

  final String rank;

  String bump(String by) {
    p('lib/lib/carrier.dart:80:10 Lvctrl_2__xmod.bump');
    return rank + by;
  }
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:86:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__xmod.low;
  final r = l.bump(a);
  sinkString(r);
}
