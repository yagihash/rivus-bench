import 'bench.dart';
import 'sites0000.dart';
import 'sites0001.dart';

class C5 {
  C5(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket5(List<Object?> pool) {
  var v = 0;
  v += site5(pool, 5);
  sink(5, v);
}

class s_C5 {
  s_C5(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket5(List<Object?> pool) {
  var v = '';
  v += s_site5(pool, 5);
  sinkString(5, v);
}

class C6 {
  C6(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket6(List<Object?> pool) {
  var v = 0;
  v += site6(pool, 6);
  sink(6, v);
}

class s_C6 {
  s_C6(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket6(List<Object?> pool) {
  var v = '';
  v += s_site6(pool, 6);
  sinkString(6, v);
}

class C7 {
  C7(this.v);
  int v;

  @override
  int get hashCode => 1;
}

void bucket7(List<Object?> pool) {
  var v = 0;
  v += site7(pool, 7);
  sink(7, v);
}

class s_C7 {
  s_C7(this.v);
  String v;

  @override
  String toString() => 'a';
}

void s_bucket7(List<Object?> pool) {
  var v = '';
  v += s_site7(pool, 7);
  sinkString(7, v);
}

class C8 {
  C8(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket8(List<Object?> pool) {
  var v = 0;
  v += site0(pool, 8);
  sink(8, v);
}

class s_C8 {
  s_C8(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket8(List<Object?> pool) {
  var v = '';
  v += s_site0(pool, 8);
  sinkString(8, v);
}

class C9 {
  C9(this.v);
  int v;

  @override
  int get hashCode => v;
}

void bucket9(List<Object?> pool) {
  var v = 0;
  v += site1(pool, 9);
  sink(9, v);
}

class s_C9 {
  s_C9(this.v);
  String v;

  @override
  String toString() => v;
}

void s_bucket9(List<Object?> pool) {
  var v = '';
  v += s_site1(pool, 9);
  sinkString(9, v);
}
