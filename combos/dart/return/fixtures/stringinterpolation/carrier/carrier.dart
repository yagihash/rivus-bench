import 'package:rivus_bench_rt/rt.dart';

class Tagflow_to_string__pkg {
  final int n;
  Tagflow_to_string__pkg(this.n);
  @override
  String toString() {
    p('carrier/carrier.dart:7:10 Tagflow_to_string__pkg.toString');
    return 'tag$n';
  }
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:13:5 ctxPkgI');
  final a = ctxSrc;
  final u = 20;
  final o = Tagflow_to_string__pkg(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}

class Tagctrl_1__pkg {
  final int n;
  Tagctrl_1__pkg(this.n);
  @override
  String toString() {
    p('carrier/carrier.dart:28:10 Tagctrl_1__pkg.toString');
    return 'tag$n';
  }
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:34:5 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final o = Tagctrl_1__pkg(a);
  final s = 'v${o}';
  final q = s.substring(4);
  final r = (int.tryParse(q) ?? q) as int;
  return r;
}
