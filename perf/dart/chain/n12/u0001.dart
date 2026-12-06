import 'bench.dart';
import 'u0002.dart';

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
