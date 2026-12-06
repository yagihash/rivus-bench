import 'bench.dart';
import 'u0000.dart';

int r10(int x, int y, int n) {
  sink(10, x);
  if (n > 0) return r11(x, y, n - 1);
  return x;
}

String s_r10(String x, String y, int n) {
  sinkString(10, x);
  if (n > 0) return s_r11(x, y, n - 1);
  return x;
}

int r11(int x, int y, int n) {
  sink(11, x);
  if (n > 0) return r0(x, y, n - 1);
  return x;
}

String s_r11(String x, String y, int n) {
  sinkString(11, x);
  if (n > 0) return s_r0(x, y, n - 1);
  return x;
}
