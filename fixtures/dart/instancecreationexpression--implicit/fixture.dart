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
  var a = Box(1);
  if (d()) {
    a = Box.named(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_implicit_arg_field() {
  p('fixture.dart:41:6 flow_implicit_arg_field');
  final a = source();
  final u = 20;
  final r = Box(a).n;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:49:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Box(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_implicit_arg_field': flow_implicit_arg_field, 'ctrl_1': ctrl_1};
