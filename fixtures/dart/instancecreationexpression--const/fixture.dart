import '../../../harness/rt/dart/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
class Box {
  final int n;
  Box(this.n) {
    p('fixture.dart:7:3 Box');
    t(2);
  }

  Box.named(this.n) {
    p('fixture.dart:12:7 Box.named');
    t(3);
  }
}

class Cst {
  final int n;
  const Cst(this.n);

  int get twice {
    p('fixture.dart:22:11 Cst.twice');
    t(4);
    return n * 2;
  }
}

void fixture() {
  p('fixture.dart:29:6 fixture');
  t(1);
  // A constant object is made at compile time: no constructor runs for it.
  final k = d()
      ? const Cst(1)
      : const Cst(2);
  var s = k.twice;
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_const_arg() {
  p('fixture.dart:42:6 flow_const_arg');
  final a = source();
  final u = 20;
  final r = const Cst(7).n + a;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:50:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = const Cst(7).n + a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg': flow_const_arg, 'ctrl_1': ctrl_1};
