import 'bench.dart';
import 'u0001.dart';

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
  c3(x, y);
}

void s_c2(String x, String y) {
  sinkString(2, x);
  s_c3(x, y);
}

void c3(int x, int y) {
  sink(3, x);
  c4(x, y);
}

void s_c3(String x, String y) {
  sinkString(3, x);
  s_c4(x, y);
}

void c4(int x, int y) {
  sink(4, x);
  c5(x, y);
}

void s_c4(String x, String y) {
  sinkString(4, x);
  s_c5(x, y);
}
