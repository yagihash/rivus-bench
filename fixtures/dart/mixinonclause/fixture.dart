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

// A class between: super.who() in a mixin reaches the superclass of the application, not the on type.
class Mid extends Base {
  @override
  String who() {
    p('fixture.dart:19:10 Mid.who');
    t(6);
    return 'mid';
  }
}

// Each mixin calls super.who(): which who() that reaches depends on the order of the mixins.
mixin A on Base {
  String who() {
    p('fixture.dart:28:10 A.who');
    t(3);
    return super.who() + 'a';
  }

  int pass(int v) {
    p('fixture.dart:34:7 A.pass');
    return super.pass(v);
  }

  int get weight => 1; // @p 20-21 fixture.dart:39:11 A.weight
}

mixin B on Base {
  String who() {
    p('fixture.dart:43:10 B.who');
    t(4);
    return super.who() + 'b';
  }
}

class AB extends Base with A, B {}

class BA extends Base with B, A {}

class MA extends Mid with A {}

void fixture() {
  p('fixture.dart:56:6 fixture');
  t(1);
  // The last mixin applied is the first in the dispatch.
  Base x = AB();
  if (d()) {
    x = BA();
  }
  final s = x.who();
  final ma = MA();
  final m = ma.who();
  final q = x.pass(2);
  if (d()) {
    final w = AB().weight;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_mixin_on_super_arg() {
  p('fixture.dart:76:6 flow_mixin_on_super_arg');
  final a = source();
  final u = 20;
  final h = AB();
  final r = h.pass(a);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:85:6 ctrl_1');
  final a = 10;
  final u = source();
  final h = AB();
  final r = h.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_mixin_on_super_arg': flow_mixin_on_super_arg, 'ctrl_1': ctrl_1};
