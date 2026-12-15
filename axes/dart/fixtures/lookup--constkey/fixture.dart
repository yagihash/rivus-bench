import 'package:rivus_bench_rt/rt.dart';

// lookup--constkey: for each type a flow function and its control, which differs from it in one line.

class SlotInt {
  final String k;
  int v;

  SlotInt(this.k, this.v);
}

class StoreInt {
  final slots = [SlotInt('a', 30), SlotInt('b', 30)];

  void put(String k, int v) {
    p('fixture.dart:15:8 StoreInt.put');
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].k == k) {
        slots[i].v = v;
      }
    }
  }

  int fetch(String k) {
    p('fixture.dart:24:7 StoreInt.fetch');
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].k == k) {
        return slots[i].v;
      }
    }
    return 30;
  }
}

void flow_int() {
  p('fixture.dart:35:6 flow_int');
  final s = StoreInt();
  s.put('a', source());
  s.put('b', 20);
  sink(s.fetch('a'));
}

void ctrl_int() {
  p('fixture.dart:43:6 ctrl_int');
  final s = StoreInt();
  s.put('a', source());
  s.put('b', 20);
  sink(s.fetch('b'));
}

class SlotString {
  final String k;
  String v;

  SlotString(this.k, this.v);
}

class StoreString {
  final slots = [SlotString('a', 'c30'), SlotString('b', 'c30')];

  void put(String k, String v) {
    p('fixture.dart:61:8 StoreString.put');
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].k == k) {
        slots[i].v = v;
      }
    }
  }

  String fetch(String k) {
    p('fixture.dart:70:10 StoreString.fetch');
    for (var i = 0; i < slots.length; i++) {
      if (slots[i].k == k) {
        return slots[i].v;
      }
    }
    return 'c30';
  }
}

void flow_string() {
  p('fixture.dart:81:6 flow_string');
  final s = StoreString();
  s.put('a', sourceString());
  s.put('b', 'c20');
  sinkString(s.fetch('a'));
}

void ctrl_string() {
  p('fixture.dart:89:6 ctrl_string');
  final s = StoreString();
  s.put('a', sourceString());
  s.put('b', 'c20');
  sinkString(s.fetch('b'));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
