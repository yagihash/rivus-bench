import 'package:rivus_bench_rt/rt.dart';

// origin--reg-wrap-2: for each type a flow function and two controls, each of which differs from it in one line.

class SubInt {
  int a;
  SubInt(this.a);

  void handle(int v) {
    p('fixture.dart:9:8 SubInt.handle');
    a = v;
  }
}

class EntryInt {
  final SubInt sub;
  EntryInt(this.sub);
}

class BusInt {
  final subs = <EntryInt>[];

  void subscribe(SubInt x) {
    p('fixture.dart:23:8 BusInt.subscribe');
    put(x);
  }

  void put(SubInt x) {
    p('fixture.dart:28:8 BusInt.put');
    subs.add(EntryInt(x));
  }
}

void flow_int() {
  p('fixture.dart:34:6 flow_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(s);
  }
  sink(o.a);
}

void ctrl_int() {
  p('fixture.dart:48:6 ctrl_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(s);
  }
  sink(o2.a);
}

void ctrl2_int() {
  p('fixture.dart:62:6 ctrl2_int');
  final o = SubInt(30);
  final o2 = SubInt(30);
  final s = source();
  final k = 20;
  final bus = BusInt();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(k);
  }
  sink(o.a);
}

class SubString {
  String a;
  SubString(this.a);

  void handle(String v) {
    p('fixture.dart:80:8 SubString.handle');
    a = v;
  }
}

class EntryString {
  final SubString sub;
  EntryString(this.sub);
}

class BusString {
  final subs = <EntryString>[];

  void subscribe(SubString x) {
    p('fixture.dart:94:8 BusString.subscribe');
    put(x);
  }

  void put(SubString x) {
    p('fixture.dart:99:8 BusString.put');
    subs.add(EntryString(x));
  }
}

void flow_string() {
  p('fixture.dart:105:6 flow_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(s);
  }
  sinkString(o.a);
}

void ctrl_string() {
  p('fixture.dart:119:6 ctrl_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(s);
  }
  sinkString(o2.a);
}

void ctrl2_string() {
  p('fixture.dart:133:6 ctrl2_string');
  final o = SubString('c30');
  final o2 = SubString('c30');
  final s = sourceString();
  final k = 'c20';
  final bus = BusString();
  bus.subscribe(o);
  for (final e in bus.subs) {
    e.sub.handle(k);
  }
  sinkString(o.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
