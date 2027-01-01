import 'package:rivus_bench_rt/rt.dart';

// origin--keep-map: for each type a flow function and two controls, each of which differs from it in one line.

class OInt {
  int a;
  OInt(this.a);
}

class RInt {
  final m = <String, OInt>{};

  OInt mk(String key) {
    p('fixture.dart:13:8 RInt.mk');
    final x = OInt(30);
    m[key] = x;
    return x;
  }
}

void flow_int() {
  p('fixture.dart:21:6 flow_int');
  final r = RInt();
  r.mk('b');
  final s = source();
  final k = 20;
  r.mk('a').a = s;
  sink(r.m['a']!.a);
}

void ctrl_int() {
  p('fixture.dart:31:6 ctrl_int');
  final r = RInt();
  r.mk('b');
  final s = source();
  final k = 20;
  r.mk('a').a = s;
  sink(r.m['b']!.a);
}

void ctrl2_int() {
  p('fixture.dart:41:6 ctrl2_int');
  final r = RInt();
  r.mk('b');
  final s = source();
  final k = 20;
  r.mk('a').a = k;
  sink(r.m['a']!.a);
}

class OString {
  String a;
  OString(this.a);
}

class RString {
  final m = <String, OString>{};

  OString mk(String key) {
    p('fixture.dart:59:11 RString.mk');
    final x = OString('c30');
    m[key] = x;
    return x;
  }
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  final r = RString();
  r.mk('b');
  final s = sourceString();
  final k = 'c20';
  r.mk('a').a = s;
  sinkString(r.m['a']!.a);
}

void ctrl_string() {
  p('fixture.dart:77:6 ctrl_string');
  final r = RString();
  r.mk('b');
  final s = sourceString();
  final k = 'c20';
  r.mk('a').a = s;
  sinkString(r.m['b']!.a);
}

void ctrl2_string() {
  p('fixture.dart:87:6 ctrl2_string');
  final r = RString();
  r.mk('b');
  final s = sourceString();
  final k = 'c20';
  r.mk('a').a = k;
  sinkString(r.m['a']!.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
