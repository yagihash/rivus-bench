import '../bench.dart';
import '../p2/u0000.dart';

void c4(int x, int y) {
  sink(4, x);
  c5(x, y);
}

void s_c4(String x, String y) {
  sinkString(4, x);
  s_c5(x, y);
}

void c5(int x, int y) {
  sink(5, x);
  c6(x, y);
}

void s_c5(String x, String y) {
  sinkString(5, x);
  s_c6(x, y);
}

void c6(int x, int y) {
  sink(6, x);
  c7(x, y);
}

void s_c6(String x, String y) {
  sinkString(6, x);
  s_c7(x, y);
}

void c7(int x, int y) {
  sink(7, x);
  c8(x, y);
}

void s_c7(String x, String y) {
  sinkString(7, x);
  s_c8(x, y);
}
