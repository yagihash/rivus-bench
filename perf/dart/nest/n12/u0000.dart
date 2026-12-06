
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

class T4 {
  final T3 inner;
  final int v;
  T4(this.inner, this.v);
}

class s_T4 {
  final s_T3 inner;
  final String v;
  s_T4(this.inner, this.v);
}
