import 'bench.dart';

class T0 {
  final int v;
  T0(this.v);
}

class s_T0 {
  final String v;
  s_T0(this.v);
}

class T1 {
  final T0 inner;
  final int v;
  T1(this.inner, this.v);
}

class s_T1 {
  final s_T0 inner;
  final String v;
  s_T1(this.inner, this.v);
}

class T2 {
  final T1 inner;
  final int v;
  T2(this.inner, this.v);
}

class s_T2 {
  final s_T1 inner;
  final String v;
  s_T2(this.inner, this.v);
}

class T3 {
  final T2 inner;
  final int v;
  T3(this.inner, this.v);
}

class s_T3 {
  final s_T2 inner;
  final String v;
  s_T3(this.inner, this.v);
}

T3 build() {
  final t0 = T0(source(0));
  final t1 = T1(t0, source(1));
  final t2 = T2(t1, source(2));
  return T3(t2, source(3));
}

void read(T3 t3) {
  final d2 = t3.inner;
  final d1 = d2.inner;
  final d0 = d1.inner;
  sink(3, t3.v);
  sink(2, d2.v);
  sink(1, d1.v);
  sink(0, d0.v);
}

s_T3 s_build() {
  final s_t0 = s_T0(sourceString(0));
  final s_t1 = s_T1(s_t0, sourceString(1));
  final s_t2 = s_T2(s_t1, sourceString(2));
  return s_T3(s_t2, sourceString(3));
}

void s_read(s_T3 s_t3) {
  final s_d2 = s_t3.inner;
  final s_d1 = s_d2.inner;
  final s_d0 = s_d1.inner;
  sinkString(3, s_t3.v);
  sinkString(2, s_d2.v);
  sinkString(1, s_d1.v);
  sinkString(0, s_d0.v);
}
