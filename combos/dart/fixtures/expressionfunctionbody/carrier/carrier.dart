import 'package:rivus_bench_rt/rt.dart';

int giveflow_arrow_body_result__pkg(int v) => v; // @p 46-47 carrier/carrier.dart:3:5 giveflow_arrow_body_result__pkg

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:5:6 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__pkg(a);
  sink(r);
}

int givectrl_1__pkg(int v) => v; // @p 30-31 carrier/carrier.dart:13:5 givectrl_1__pkg

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__pkg(a);
  sink(r);
}
