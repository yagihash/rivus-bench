import 'bench.dart';

int r0(int x, int y, int n) {
  sink(0, x);
  if (n > 0) return r1(x, y, n - 1);
  return x;
}

String s_r0(String x, String y, int n) {
  sinkString(0, x);
  if (n > 0) return s_r1(x, y, n - 1);
  return x;
}

int r1(int x, int y, int n) {
  sink(1, x);
  if (n > 0) return r2(x, y, n - 1);
  return x;
}

String s_r1(String x, String y, int n) {
  sinkString(1, x);
  if (n > 0) return s_r2(x, y, n - 1);
  return x;
}

int r2(int x, int y, int n) {
  sink(2, x);
  if (n > 0) return r0(x, y, n - 1);
  return x;
}

String s_r2(String x, String y, int n) {
  sinkString(2, x);
  if (n > 0) return s_r0(x, y, n - 1);
  return x;
}
