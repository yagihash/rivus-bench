part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__file(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__file(second: var v)) {
    sink(v);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__file(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__file(second: var v)) {
    sink(v);
  }
}

void ctxFileSI(String ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileSI');
  final a = "c10";
  final b = ctxSrc;
  final pr = Pairflow_patfield_second_string__file(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string__file(second: var v)) {
    sinkString(v);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2__file(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_2__file(second: var v)) {
    sinkString(v);
  }
}
