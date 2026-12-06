import 'bench.dart';
import 'u0000.dart';

void u10() {
  final k = source(10);
  sink(10, apply((int x) => x + k, 1));
}

void s_u10() {
  final k = sourceString(10);
  sinkString(10, s_apply((String x) => x + k, 'a'));
}

void u11() {
  final k = source(11);
  sink(11, apply((int x) => x + k, 1));
}

void s_u11() {
  final k = sourceString(11);
  sinkString(11, s_apply((String x) => x + k, 'a'));
}
