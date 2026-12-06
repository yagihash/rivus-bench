import '../bench.dart';
import '../api/api.dart';

class A8 implements Op {
  final int c;
  A8(this.c);
  int apply(int x) => x + c;
}

void u8() {
  final Op o = A8(18);
  sink(8, o.apply(source(8)));
}

class A9 implements Op {
  final int c;
  A9(this.c);
  int apply(int x) => x + c;
}

void u9() {
  final Op o = A9(19);
  sink(9, o.apply(source(9)));
}

class A10 implements Op {
  final int c;
  A10(this.c);
  int apply(int x) => x + c;
}

void u10() {
  final Op o = A10(20);
  sink(10, o.apply(source(10)));
}

class A11 implements Op {
  final int c;
  A11(this.c);
  int apply(int x) => x + c;
}

void u11() {
  final Op o = A11(21);
  sink(11, o.apply(source(11)));
}

class S_A8 implements S_Op {
  final String c;
  S_A8(this.c);
  String apply(String x) => x + c;
}

void s_u8() {
  final S_Op o = S_A8('18');
  sinkString(8, o.apply(sourceString(8)));
}

class S_A9 implements S_Op {
  final String c;
  S_A9(this.c);
  String apply(String x) => x + c;
}

void s_u9() {
  final S_Op o = S_A9('19');
  sinkString(9, o.apply(sourceString(9)));
}

class S_A10 implements S_Op {
  final String c;
  S_A10(this.c);
  String apply(String x) => x + c;
}

void s_u10() {
  final S_Op o = S_A10('20');
  sinkString(10, o.apply(sourceString(10)));
}

class S_A11 implements S_Op {
  final String c;
  S_A11(this.c);
  String apply(String x) => x + c;
}

void s_u11() {
  final S_Op o = S_A11('21');
  sinkString(11, o.apply(sourceString(11)));
}
