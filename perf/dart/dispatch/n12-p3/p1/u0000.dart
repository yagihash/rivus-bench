import '../bench.dart';
import '../api/api.dart';

class A4 implements Op {
  final int c;
  A4(this.c);
  int apply(int x) => x + c;
}

void u4() {
  final Op o = A4(14);
  sink(4, o.apply(source(4)));
}

class A5 implements Op {
  final int c;
  A5(this.c);
  int apply(int x) => x + c;
}

void u5() {
  final Op o = A5(15);
  sink(5, o.apply(source(5)));
}

class A6 implements Op {
  final int c;
  A6(this.c);
  int apply(int x) => x + c;
}

void u6() {
  final Op o = A6(16);
  sink(6, o.apply(source(6)));
}

class A7 implements Op {
  final int c;
  A7(this.c);
  int apply(int x) => x + c;
}

void u7() {
  final Op o = A7(17);
  sink(7, o.apply(source(7)));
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

class S_A5 implements S_Op {
  final String c;
  S_A5(this.c);
  String apply(String x) => x + c;
}

void s_u5() {
  final S_Op o = S_A5('15');
  sinkString(5, o.apply(sourceString(5)));
}

class S_A6 implements S_Op {
  final String c;
  S_A6(this.c);
  String apply(String x) => x + c;
}

void s_u6() {
  final S_Op o = S_A6('16');
  sinkString(6, o.apply(sourceString(6)));
}

class S_A7 implements S_Op {
  final String c;
  S_A7(this.c);
  String apply(String x) => x + c;
}

void s_u7() {
  final S_Op o = S_A7('17');
  sinkString(7, o.apply(sourceString(7)));
}
