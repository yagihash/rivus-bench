import 'bench.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

void build0(List<Object?> pool) {
  pool[0] = C0(source(0));
  pool[1] = C1(source(1));
  pool[2] = C2(source(2));
  pool[3] = C3(source(3));
  pool[4] = C4(source(4));
  final o5 = C5(source(5));
  o5.v = 1;
  pool[5] = o5;
  pool[6] = C6(source(6));
  pool[7] = C7(source(7));
  pool[8] = C8(source(8));
  pool[9] = C9(source(9));
  pool[10] = C10(source(10));
  final o11 = C11(source(11));
  o11.v = 1;
  pool[11] = o11;
}

void run0(List<Object?> pool) {
  bucket0(pool);
  bucket1(pool);
  bucket2(pool);
  bucket3(pool);
  bucket4(pool);
  bucket5(pool);
  bucket6(pool);
  bucket7(pool);
  bucket8(pool);
  bucket9(pool);
  bucket10(pool);
  bucket11(pool);
}

void quiet0(List<Object?> pool) {
  sink(12, pool[1].hashCode);
  sink(13, pool[7].hashCode);
}

void drive() {
  final pool = List<Object?>.filled(12, null);
  build0(pool);
  run0(pool);
  quiet0(pool);
}

void s_build0(List<Object?> pool) {
  pool[0] = s_C0(sourceString(0));
  pool[1] = s_C1(sourceString(1));
  pool[2] = s_C2(sourceString(2));
  pool[3] = s_C3(sourceString(3));
  pool[4] = s_C4(sourceString(4));
  final o5 = s_C5(sourceString(5));
  o5.v = 'a';
  pool[5] = o5;
  pool[6] = s_C6(sourceString(6));
  pool[7] = s_C7(sourceString(7));
  pool[8] = s_C8(sourceString(8));
  pool[9] = s_C9(sourceString(9));
  pool[10] = s_C10(sourceString(10));
  final o11 = s_C11(sourceString(11));
  o11.v = 'a';
  pool[11] = o11;
}

void s_run0(List<Object?> pool) {
  s_bucket0(pool);
  s_bucket1(pool);
  s_bucket2(pool);
  s_bucket3(pool);
  s_bucket4(pool);
  s_bucket5(pool);
  s_bucket6(pool);
  s_bucket7(pool);
  s_bucket8(pool);
  s_bucket9(pool);
  s_bucket10(pool);
  s_bucket11(pool);
}

void s_quiet0(List<Object?> pool) {
  sinkString(12, pool[1].toString());
  sinkString(13, pool[7].toString());
}

void s_drive() {
  final pool = List<Object?>.filled(12, null);
  s_build0(pool);
  s_run0(pool);
  s_quiet0(pool);
}
