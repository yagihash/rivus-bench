import 'bench.dart';
import 'sites0000.dart';

class C0 {
  C0(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket0(List<Object?> pool) {
  var v = 0;
  v += site0(pool, 0);
  v += site3(pool, 0);
  v += site6(pool, 0);
  sink(0, v);
}

class s_C0 {
  s_C0(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket0(List<Object?> pool) {
  var v = '';
  v += s_site0(pool, 0);
  v += s_site3(pool, 0);
  v += s_site6(pool, 0);
  sinkString(0, v);
}

class C1 {
  C1(this.v);
  int v;

  @override
  int get hashCode => 1;
}

void bucket1(List<Object?> pool) {
  var v = 0;
  v += site1(pool, 1);
  v += site4(pool, 1);
  v += site7(pool, 1);
  sink(1, v);
}

class s_C1 {
  s_C1(this.v);
  String v;

  @override
  String toString() => 'a';
}

void s_bucket1(List<Object?> pool) {
  var v = '';
  v += s_site1(pool, 1);
  v += s_site4(pool, 1);
  v += s_site7(pool, 1);
  sinkString(1, v);
}

class C2 {
  C2(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket2(List<Object?> pool) {
  var v = 0;
  v += site2(pool, 2);
  v += site5(pool, 2);
  sink(2, v);
}

class s_C2 {
  s_C2(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket2(List<Object?> pool) {
  var v = '';
  v += s_site2(pool, 2);
  v += s_site5(pool, 2);
  sinkString(2, v);
}
