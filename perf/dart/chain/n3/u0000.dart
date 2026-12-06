import 'bench.dart';

void c0(int x, int y) {
  sink(0, x);
  c1(x, y);
}

void s_c0(String x, String y) {
  sinkString(0, x);
  s_c1(x, y);
}

void c1(int x, int y) {
  sink(1, x);
  c2(x, y);
}

void s_c1(String x, String y) {
  sinkString(1, x);
  s_c2(x, y);
}

void c2(int x, int y) {
  sink(2, x);
  sink(3, y);
  final z = x >= 0 ? 1 : 0;
  sink(4, z);
}

void s_c2(String x, String y) {
  sinkString(2, x);
  sinkString(3, y);
  final z = x.length > 5 ? 'a' : '';
  sinkString(4, z);
}
