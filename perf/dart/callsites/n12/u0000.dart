import 'bench.dart';

int id(int x) => x;

String s_id(String x) => x;

void u0() {
  sink(0, id(source(0)));
}

void s_u0() {
  sinkString(0, s_id(sourceString(0)));
}

void u1() {
  sink(1, id(source(1)));
}

void s_u1() {
  sinkString(1, s_id(sourceString(1)));
}

void u2() {
  sink(2, id(source(2)));
}

void s_u2() {
  sinkString(2, s_id(sourceString(2)));
}

void u3() {
  sink(3, id(source(3)));
}

void s_u3() {
  sinkString(3, s_id(sourceString(3)));
}

void u4() {
  sink(4, id(source(4)));
}

void s_u4() {
  sinkString(4, s_id(sourceString(4)));
}
