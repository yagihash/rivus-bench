import 'package:rivus_bench_rt/rt.dart';

// origin--reg-wrap-set: for each type a flow function and two controls, each of which differs from it in one line.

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
  final subs = <EntryInt>[EntryInt(SubInt(30))];

  void subscribe(SubInt x) {
    p('fixture.dart:23:8 BusInt.subscribe');
    subs[0] = EntryInt(x);
  }
}

void flow_int() {
  p('fixture.dart:29:6 flow_int');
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
  p('fixture.dart:43:6 ctrl_int');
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
  p('fixture.dart:57:6 ctrl2_int');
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
    p('fixture.dart:75:8 SubString.handle');
    a = v;
  }
}

class EntryString {
  final SubString sub;
  EntryString(this.sub);
}

class BusString {
  final subs = <EntryString>[EntryString(SubString('c30'))];

  void subscribe(SubString x) {
    p('fixture.dart:89:8 BusString.subscribe');
    subs[0] = EntryString(x);
  }
}

void flow_string() {
  p('fixture.dart:95:6 flow_string');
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
  p('fixture.dart:109:6 ctrl_string');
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
  p('fixture.dart:123:6 ctrl2_string');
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
