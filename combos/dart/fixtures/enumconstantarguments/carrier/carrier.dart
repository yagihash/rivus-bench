import 'package:rivus_bench_rt/rt.dart';

enum Lvflow_enum_method_arg__pkg {
  low(0),
  high(-5);

  const Lvflow_enum_method_arg__pkg(this.rank);

  final int rank;

  int bump(int by) {
    p('carrier/carrier.dart:11:7 Lvflow_enum_method_arg__pkg.bump');
    return rank + by;
  }
}

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final l = Lvflow_enum_method_arg__pkg.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvctrl_1__pkg {
  low(0),
  high(-5);

  const Lvctrl_1__pkg(this.rank);

  final int rank;

  int bump(int by) {
    p('carrier/carrier.dart:34:7 Lvctrl_1__pkg.bump');
    return rank + by;
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:40:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final l = Lvctrl_1__pkg.low;
  final r = l.bump(a);
  sink(r);
}

enum Lvflow_enum_method_arg_string__pkg {
  low(""),
  high("mark");

  const Lvflow_enum_method_arg_string__pkg(this.rank);

  final String rank;

  String bump(String by) {
    p('carrier/carrier.dart:57:10 Lvflow_enum_method_arg_string__pkg.bump');
    return rank + by;
  }
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:63:6 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final l = Lvflow_enum_method_arg_string__pkg.low;
  final r = l.bump(a);
  sinkString(r);
}

enum Lvctrl_2__pkg {
  low(""),
  high("mark");

  const Lvctrl_2__pkg(this.rank);

  final String rank;

  String bump(String by) {
    p('carrier/carrier.dart:80:10 Lvctrl_2__pkg.bump');
    return rank + by;
  }
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:86:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final l = Lvctrl_2__pkg.low;
  final r = l.bump(a);
  sinkString(r);
}
