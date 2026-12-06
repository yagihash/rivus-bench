import 'bench.dart';

abstract class Op {
  int apply(int x);
}

class A0 implements Op {
  final int c;
  A0(this.c);
  int apply(int x) => x + c;
}

void u0() {
  final Op o = A0(10);
  sink(0, o.apply(source(0)));
}

class A1 implements Op {
  final int c;
  A1(this.c);
  int apply(int x) => x + c;
}

void u1() {
  final Op o = A1(11);
  sink(1, o.apply(source(1)));
}

class A2 implements Op {
  final int c;
  A2(this.c);
  int apply(int x) => x + c;
}

void u2() {
  final Op o = A2(12);
  sink(2, o.apply(source(2)));
}

class A3 implements Op {
  final int c;
  A3(this.c);
  int apply(int x) => x + c;
}

void u3() {
  final Op o = A3(13);
  sink(3, o.apply(source(3)));
}

class A4 implements Op {
  final int c;
  A4(this.c);
  int apply(int x) => x + c;
}

void u4() {
  final Op o = A4(14);
  sink(4, o.apply(source(4)));
}

abstract class S_Op {
  String apply(String x);
}

class S_A0 implements S_Op {
  final String c;
  S_A0(this.c);
  String apply(String x) => x + c;
}

void s_u0() {
  final S_Op o = S_A0('10');
  sinkString(0, o.apply(sourceString(0)));
}

class S_A1 implements S_Op {
  final String c;
  S_A1(this.c);
  String apply(String x) => x + c;
}

void s_u1() {
  final S_Op o = S_A1('11');
  sinkString(1, o.apply(sourceString(1)));
}

class S_A2 implements S_Op {
  final String c;
  S_A2(this.c);
  String apply(String x) => x + c;
}

void s_u2() {
  final S_Op o = S_A2('12');
  sinkString(2, o.apply(sourceString(2)));
}

class S_A3 implements S_Op {
  final String c;
  S_A3(this.c);
  String apply(String x) => x + c;
}

void s_u3() {
  final S_Op o = S_A3('13');
  sinkString(3, o.apply(sourceString(3)));
}

class S_A4 implements S_Op {
  final String c;
  S_A4(this.c);
  String apply(String x) => x + c;
}

void s_u4() {
  final S_Op o = S_A4('14');
  sinkString(4, o.apply(sourceString(4)));
}
