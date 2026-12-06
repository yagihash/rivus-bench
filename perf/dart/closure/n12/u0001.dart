import 'bench.dart';
import 'u0000.dart';

void u5() {
  final k = source(5);
  sink(5, apply((int x) => x + k, 1));
}

void s_u5() {
  final k = sourceString(5);
  sinkString(5, s_apply((String x) => x + k, 'a'));
}

void u6() {
  final k = source(6);
  sink(6, apply((int x) => x + k, 1));
}

void s_u6() {
  final k = sourceString(6);
  sinkString(6, s_apply((String x) => x + k, 'a'));
}

void u7() {
  final k = source(7);
  sink(7, apply((int x) => x + k, 1));
}

void s_u7() {
  final k = sourceString(7);
  sinkString(7, s_apply((String x) => x + k, 'a'));
}

void u8() {
  final k = source(8);
  sink(8, apply((int x) => x + k, 1));
}

void s_u8() {
  final k = sourceString(8);
  sinkString(8, s_apply((String x) => x + k, 'a'));
}

void u9() {
  final k = source(9);
  sink(9, apply((int x) => x + k, 1));
}

void s_u9() {
  final k = sourceString(9);
  sinkString(9, s_apply((String x) => x + k, 'a'));
}
