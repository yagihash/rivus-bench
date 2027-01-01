import 'package:rivus_bench_rt/rt.dart';

// origin--keep-field: for each type a flow function and two controls, each of which differs from it in one line.

class OInt {
  int a;
  OInt(this.a);
}

class RInt {
  OInt? c;

  OInt mk() {
    p('fixture.dart:13:8 RInt.mk');
    final x = OInt(30);
    c = x;
    return x;
  }
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final r = RInt();
  final r2 = RInt();
  r2.mk();
  final s = source();
  final k = 20;
  r.mk().a = s;
  sink(r.c!.a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final r = RInt();
  final r2 = RInt();
  r2.mk();
  final s = source();
  final k = 20;
  r.mk().a = s;
  sink(r2.c!.a);
}

void ctrl2_int() {
  p('fixture.dart:43:6 ctrl2_int');
  final r = RInt();
  final r2 = RInt();
  r2.mk();
  final s = source();
  final k = 20;
  r.mk().a = k;
  sink(r.c!.a);
}

class OString {
  String a;
  OString(this.a);
}

class RString {
  OString? c;

  OString mk() {
    p('fixture.dart:62:11 RString.mk');
    final x = OString('c30');
    c = x;
    return x;
  }
}

void flow_string() {
  p('fixture.dart:70:6 flow_string');
  final r = RString();
  final r2 = RString();
  r2.mk();
  final s = sourceString();
  final k = 'c20';
  r.mk().a = s;
  sinkString(r.c!.a);
}

void ctrl_string() {
  p('fixture.dart:81:6 ctrl_string');
  final r = RString();
  final r2 = RString();
  r2.mk();
  final s = sourceString();
  final k = 'c20';
  r.mk().a = s;
  sinkString(r2.c!.a);
}

void ctrl2_string() {
  p('fixture.dart:92:6 ctrl2_string');
  final r = RString();
  final r2 = RString();
  r2.mk();
  final s = sourceString();
  final k = 'c20';
  r.mk().a = k;
  sinkString(r.c!.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
