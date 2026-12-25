import 'bench.dart';
import 'u0000.dart';

void build0(List<Object?> pool) {
  pool[0] = C0(source(0));
  pool[1] = C1(source(1));
  pool[2] = C2(source(2));
}

void run0(List<Object?> pool) {
  bucket0(pool);
  bucket1(pool);
  bucket2(pool);
}

void quiet0(List<Object?> pool) {
  sink(3, pool[1].hashCode);
}

void drive() {
  final pool = List<Object?>.filled(3, null);
  build0(pool);
  run0(pool);
  quiet0(pool);
}

void s_build0(List<Object?> pool) {
  pool[0] = s_C0(sourceString(0));
  pool[1] = s_C1(sourceString(1));
  pool[2] = s_C2(sourceString(2));
}

void s_run0(List<Object?> pool) {
  s_bucket0(pool);
  s_bucket1(pool);
  s_bucket2(pool);
}

void s_quiet0(List<Object?> pool) {
  sinkString(3, pool[1].toString());
}

void s_drive() {
  final pool = List<Object?>.filled(3, null);
  s_build0(pool);
  s_run0(pool);
  s_quiet0(pool);
}
