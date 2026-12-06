import '../bench.dart';

void c8(int x, int y) {
  sink(8, x);
  c9(x, y);
}

void s_c8(String x, String y) {
  sinkString(8, x);
  s_c9(x, y);
}

void c9(int x, int y) {
  sink(9, x);
  c10(x, y);
}

void s_c9(String x, String y) {
  sinkString(9, x);
  s_c10(x, y);
}

void c10(int x, int y) {
  sink(10, x);
  c11(x, y);
}

void s_c10(String x, String y) {
  sinkString(10, x);
  s_c11(x, y);
}

void c11(int x, int y) {
  sink(11, x);
  sink(12, y);
  final z = x >= 0 ? 1 : 0;
  sink(13, z);
}

void s_c11(String x, String y) {
  sinkString(11, x);
  sinkString(12, y);
  final z = x.length > 5 ? 'a' : '';
  sinkString(13, z);
}
