import '../../../harness/rt/dart/rt.dart';

class Base {
  String who() {
    p('fixture.dart:4:10 Base.who');
    t(2);
    return 'base';
  }

  int pass(int v) {
    p('fixture.dart:10:7 Base.pass');
    return v;
  }
}

// Each mixin calls super.who(): which who() that reaches depends on the order of the mixins.
mixin A on Base {
  String who() {
    p('fixture.dart:18:10 A.who');
    t(3);
    return super.who() + 'a';
  }

  int pass(int v) {
    p('fixture.dart:24:7 A.pass');
    return super.pass(v);
  }

  int get weight => (p('fixture.dart:29:11 A.weight'), 1).$2;
}

mixin B on Base {
  String who() {
    p('fixture.dart:33:10 B.who');
    t(4);
    return super.who() + 'b';
  }
}

class AB extends Base with A, B {}

class BA extends Base with B, A {}

void fixture() {
  p('fixture.dart:44:6 fixture');
  t(1);
  // The last mixin applied is the first in the dispatch.
  Base x = AB();
  if (d()) {
    x = BA();
  }
  final s = x.who();
  final q = x.pass(2);
  if (d()) {
    final w = AB().weight;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_mixin_super_arg() {
  p('fixture.dart:62:6 flow_mixin_super_arg');
  final a = source();
  final u = 20;
  final o = AB();
  final r = o.pass(a);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:71:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = AB();
  final r = o.pass(a);
  sink(r);
}
