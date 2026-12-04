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

// A mixin without an on clause: its members join the class that applies it.
mixin Tally {
  int n = 0;

  int bump(int by) {
    p('fixture.dart:44:7 Tally.bump');
    n += by;
    t(5);
    return n;
  }
}

class Counter with Tally {}

class AB extends Base with A, B {}

class BA extends Base with B, A {}

void fixture() {
  p('fixture.dart:58:6 fixture');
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
  final c = Counter();
  c.bump(1);
  t(9);
}
