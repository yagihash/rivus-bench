import 'bench.dart';
import 'u0002.dart';

int r5(int x, int y, int n) {
  sink(5, x);
  if (n > 0) return r6(x, y, n - 1);
  return x;
}

String s_r5(String x, String y, int n) {
  sinkString(5, x);
  if (n > 0) return s_r6(x, y, n - 1);
  return x;
}

int r6(int x, int y, int n) {
  sink(6, x);
  if (n > 0) return r7(x, y, n - 1);
  return x;
}

String s_r6(String x, String y, int n) {
  sinkString(6, x);
  if (n > 0) return s_r7(x, y, n - 1);
  return x;
}

int r7(int x, int y, int n) {
  sink(7, x);
  if (n > 0) return r8(x, y, n - 1);
  return x;
}

String s_r7(String x, String y, int n) {
  sinkString(7, x);
  if (n > 0) return s_r8(x, y, n - 1);
  return x;
}

int r8(int x, int y, int n) {
  sink(8, x);
  if (n > 0) return r9(x, y, n - 1);
  return x;
}

String s_r8(String x, String y, int n) {
  sinkString(8, x);
  if (n > 0) return s_r9(x, y, n - 1);
  return x;
}

int r9(int x, int y, int n) {
  sink(9, x);
  if (n > 0) return r10(x, y, n - 1);
  return x;
}

String s_r9(String x, String y, int n) {
  sinkString(9, x);
  if (n > 0) return s_r10(x, y, n - 1);
  return x;
}
