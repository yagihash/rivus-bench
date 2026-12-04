import '../../../harness/rt/dart/rt.dart';

// Refutable patterns in switch and if-case. The value comes from d(), so both the
// matching and the failing path run.
class Num {
  final int v;
  const Num(this.v);

  // A relational pattern calls this operator on the value: an implicit call.
  bool operator <(Num o) {
    p('fixture.dart:10:17 Num.<');
    t(7);
    return v < o.v;
  }

  // A constant pattern compares the constant with the value through this operator.
  @override
  bool operator ==(Object o) {
    p('fixture.dart:18:17 Num.==');
    t(8);
    return o is Num && o.v == v;
  }

  @override
  int get hashCode => v; // @p 22-23 fixture.dart:25:11 Num.hashCode
}

void fixture() {
  p('fixture.dart:28:6 fixture');
  t(1);
  const two = Num(2);
  const nine = Num(9);
  final v = d() ? two : nine;
  if (v case < const Num(5) when d()) {
    t(2);
  } else {
    t(3);
  }
  t(9);
}
