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

class Pair<T> {
  final T a;
  Pair(this.a) {
    p('fixture.dart:20:3 Pair');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:26:6 fixture');
  t(1);
  // Torn-off constructors, called later: through a variable and by the SDK.
  var f = Box.new;
  var g = Box.named;
  var p = Pair<int>.new;
  var a = f(1);
  if (d()) {
    a = g(2);
  }
  var q = p(3);
  var xs = [5]
      .map(Box.new)
      .toList();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_tearoff_arg_field() {
  p('fixture.dart:46:6 flow_tearoff_arg_field');
  final a = source();
  final u = 20;
  final f = Box.named;
  final r = f(a).n;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:55:6 ctrl_1');
  final a = 10;
  final u = source();
  final f = Box.named;
  final r = f(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field': flow_tearoff_arg_field, 'ctrl_1': ctrl_1};
