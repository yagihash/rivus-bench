import '../../../harness/rt/dart/rt.dart';

class Base {
  String who() {
    final $a = p('fixture.dart:4:10 Base.who'); try {
    t(2);
    return 'base';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int pass(int v) {
    final $a = p('fixture.dart:10:7 Base.pass'); try {
    return v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

// A class between: super.who() in a mixin reaches the superclass of the application, not the on type.
class Mid extends Base {
  @override
  String who() {
    final $a = p('fixture.dart:19:10 Mid.who'); try {
    t(6);
    return 'mid';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

// Each mixin calls super.who(): which who() that reaches depends on the order of the mixins.
mixin A on Base {
  String who() {
    final $a = p('fixture.dart:28:10 A.who'); try {
    t(3);
    return super.who() + 'a';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int pass(int v) {
    final $a = p('fixture.dart:34:7 A.pass'); try {
    return super.pass(v);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get weight => px(p('fixture.dart:39:11 A.weight'), () => 1);
}

mixin B on Base {
  String who() {
    final $a = p('fixture.dart:43:10 B.who'); try {
    t(4);
    return super.who() + 'b';
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

// A mixin without an on clause: its members join the class that applies it.
mixin Tally {
  int n = 0;

  int bump(int by) {
    final $a = p('fixture.dart:54:7 Tally.bump'); try {
    n += by;
    t(5);
    return n;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

class Counter with Tally {}

class AB extends Base with A, B {}

class BA extends Base with B, A {}

class MA extends Mid with A {}

void fixture() {
  final $a = p('fixture.dart:70:6 fixture'); try {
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
  final c = Counter();
  c.bump(1);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
