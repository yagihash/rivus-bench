import '../../../harness/rt/dart/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
// The constants of an enum choose their constructor with a selector: `.new` or `.named`.
// The constants are compile-time objects, so what runs is what is read from the one picked.
enum Lv {
  low(1),
  mid.new(3),
  high.named(5);

  const Lv(this.r);
  const Lv.named(int v) : r = v * 2;

  final int r;

  int get doubled {
    final $a = p('fixture.dart:17:11 Lv.doubled'); try {
    t(2);
    return r * 2;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:24:6 fixture'); try {
  t(1);
  var l = d() ? Lv.low : Lv.mid;
  if (d()) {
    l = Lv.high;
  }
  var s = l.doubled;
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
