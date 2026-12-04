import '../../../harness/rt/dart/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
// The name of the constructor is the type with its type arguments, and `.name` for a named one.
class Pair<T> {
  final T a;
  Pair(this.a) {
    p('fixture.dart:8:3 Pair');
    t(2);
  }

  Pair.of(this.a) {
    p('fixture.dart:13:8 Pair.of');
    t(3);
  }
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  var p = Pair<int>(1);
  if (d()) {
    p = new Pair<int>.of(2);
  } else {
    p = Pair<int>.of(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_named_arg_field() {
  p('fixture.dart:33:6 flow_named_arg_field');
  final a = source();
  final u = 20;
  final r = new Pair<int>.of(a).a;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:41:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = new Pair<int>.of(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field': flow_named_arg_field, 'ctrl_1': ctrl_1};
