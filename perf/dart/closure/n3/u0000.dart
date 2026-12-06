import 'bench.dart';

int apply(int Function(int) f, int x) => f(x);

String s_apply(String Function(String) f, String x) => f(x);

void u0() {
  final k = source(0);
  sink(0, apply((int x) => x + k, 1));
}

void s_u0() {
  final k = sourceString(0);
  sinkString(0, s_apply((String x) => x + k, 'a'));
}

void u1() {
  final k = source(1);
  sink(1, apply((int x) => x + k, 1));
}

void s_u1() {
  final k = sourceString(1);
  sinkString(1, s_apply((String x) => x + k, 'a'));
}

void u2() {
  final k = source(2);
  sink(2, apply((int x) => x + k, 1));
}

void s_u2() {
  final k = sourceString(2);
  sinkString(2, s_apply((String x) => x + k, 'a'));
}
