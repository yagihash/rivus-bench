import 'bench.dart';
import 'sites0000.dart';

class C10 {
  C10(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket10(List<Object?> pool) {
  var v = 0;
  v += site2(pool, 10);
  sink(10, v);
}

class s_C10 {
  s_C10(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket10(List<Object?> pool) {
  var v = '';
  v += s_site2(pool, 10);
  sinkString(10, v);
}

class C11 {
  C11(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket11(List<Object?> pool) {
  var v = 0;
  v += site3(pool, 11);
  sink(11, v);
}

class s_C11 {
  s_C11(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket11(List<Object?> pool) {
  var v = '';
  v += s_site3(pool, 11);
  sinkString(11, v);
}
