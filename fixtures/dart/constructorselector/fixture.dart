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
    p('fixture.dart:17:11 Lv.doubled');
    t(2);
    return r * 2;
  }
}

void fixture() {
  p('fixture.dart:24:6 fixture');
  t(1);
  var l = d() ? Lv.low : Lv.mid;
  if (d()) {
    l = Lv.high;
  }
  var s = l.doubled;
  t(9);
}
