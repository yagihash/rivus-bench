import 'bench.dart';
import 'u0000.dart';
import 'u0001.dart';

class T10 {
  final T9 inner;
  final int v;
  T10(this.inner, this.v);
}

class s_T10 {
  final s_T9 inner;
  final String v;
  s_T10(this.inner, this.v);
}

class T11 {
  final T10 inner;
  final int v;
  T11(this.inner, this.v);
}

class s_T11 {
  final s_T10 inner;
  final String v;
  s_T11(this.inner, this.v);
}

class T12 {
  final T11 inner;
  final int v;
  T12(this.inner, this.v);
}

class s_T12 {
  final s_T11 inner;
  final String v;
  s_T12(this.inner, this.v);
}

T12 build() {
  final t0 = T0(source(0));
  final t1 = T1(t0, source(1));
  final t2 = T2(t1, source(2));
  final t3 = T3(t2, source(3));
  final t4 = T4(t3, source(4));
  final t5 = T5(t4, source(5));
  final t6 = T6(t5, source(6));
  final t7 = T7(t6, source(7));
  final t8 = T8(t7, source(8));
  final t9 = T9(t8, source(9));
  final t10 = T10(t9, source(10));
  final t11 = T11(t10, source(11));
  return T12(t11, source(12));
}

void read(T12 t12) {
  final d11 = t12.inner;
  final d10 = d11.inner;
  final d9 = d10.inner;
  final d8 = d9.inner;
  final d7 = d8.inner;
  final d6 = d7.inner;
  final d5 = d6.inner;
  final d4 = d5.inner;
  final d3 = d4.inner;
  final d2 = d3.inner;
  final d1 = d2.inner;
  final d0 = d1.inner;
  sink(12, t12.v);
  sink(11, d11.v);
  sink(10, d10.v);
  sink(9, d9.v);
  sink(8, d8.v);
  sink(7, d7.v);
  sink(6, d6.v);
  sink(5, d5.v);
  sink(4, d4.v);
  sink(3, d3.v);
  sink(2, d2.v);
  sink(1, d1.v);
  sink(0, d0.v);
}

s_T12 s_build() {
  final s_t0 = s_T0(sourceString(0));
  final s_t1 = s_T1(s_t0, sourceString(1));
  final s_t2 = s_T2(s_t1, sourceString(2));
  final s_t3 = s_T3(s_t2, sourceString(3));
  final s_t4 = s_T4(s_t3, sourceString(4));
  final s_t5 = s_T5(s_t4, sourceString(5));
  final s_t6 = s_T6(s_t5, sourceString(6));
  final s_t7 = s_T7(s_t6, sourceString(7));
  final s_t8 = s_T8(s_t7, sourceString(8));
  final s_t9 = s_T9(s_t8, sourceString(9));
  final s_t10 = s_T10(s_t9, sourceString(10));
  final s_t11 = s_T11(s_t10, sourceString(11));
  return s_T12(s_t11, sourceString(12));
}

void s_read(s_T12 s_t12) {
  final s_d11 = s_t12.inner;
  final s_d10 = s_d11.inner;
  final s_d9 = s_d10.inner;
  final s_d8 = s_d9.inner;
  final s_d7 = s_d8.inner;
  final s_d6 = s_d7.inner;
  final s_d5 = s_d6.inner;
  final s_d4 = s_d5.inner;
  final s_d3 = s_d4.inner;
  final s_d2 = s_d3.inner;
  final s_d1 = s_d2.inner;
  final s_d0 = s_d1.inner;
  sinkString(12, s_t12.v);
  sinkString(11, s_d11.v);
  sinkString(10, s_d10.v);
  sinkString(9, s_d9.v);
  sinkString(8, s_d8.v);
  sinkString(7, s_d7.v);
  sinkString(6, s_d6.v);
  sinkString(5, s_d5.v);
  sinkString(4, s_d4.v);
  sinkString(3, s_d3.v);
  sinkString(2, s_d2.v);
  sinkString(1, s_d1.v);
  sinkString(0, s_d0.v);
}
