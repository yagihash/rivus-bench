import 'package:rivus_bench_rt/rt.dart';

// origin--reg-plain: for each type a flow function and two controls, each of which differs from it in one line.

class SubInt {
  int a;
  SubInt(this.a);

  void handle(int v) {
    p('fixture.dart:9:8 SubInt.handle');
    a = v;
  }
}

class BusInt {
  final subs = <SubInt>[];

  void subscribe(SubInt x) {
    p('fixture.dart:18:8 BusInt.subscribe');
    subs.add(x);
  }
}

void flow_int() {
  p('fixture.dart:24:6 flow_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(s);
  }
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:38:6 ctrl_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(s);
  }
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:52:6 ctrl2_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(k);
  }
  sink(o.a);
}

class SubString {
  String a;
  SubString(this.a);

  void handle(String v) {
    p('fixture.dart:70:8 SubString.handle');
    a = v;
  }
}

class BusString {
  final subs = <SubString>[];

  void subscribe(SubString x) {
    p('fixture.dart:79:8 BusString.subscribe');
    subs.add(x);
  }
}

void flow_string() {
  p('fixture.dart:85:6 flow_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(s);
  }
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:99:6 ctrl_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(s);
  }
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:113:6 ctrl2_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.handle(k);
  }
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
