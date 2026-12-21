import 'bench.dart';
import 'wrap.dart';

void h0(int r) {
  sink(0, r);
}

void u0() {
  build0(h0)(source(0));
}

void s_h0(String r) {
  sinkString(0, r);
}

void s_u0() {
  s_build0(s_h0)(sourceString(0));
}

void h1(int r) {
  sink(1, 1);
}

void u1() {
  build0(h1)(source(1));
}

void s_h1(String r) {
  sinkString(1, 'a');
}

void s_u1() {
  s_build0(s_h1)(sourceString(1));
}

void h2(int r) {
  sink(2, r);
}

void u2() {
  cbuild0(h2)(source(2));
}

void s_h2(String r) {
  sinkString(2, r);
}

void s_u2() {
  s_cbuild0(s_h2)(sourceString(2));
}
