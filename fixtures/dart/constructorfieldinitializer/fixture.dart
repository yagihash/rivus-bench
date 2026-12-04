import '../../../harness/rt/dart/rt.dart';

// The initializer list runs as written, after the field initializers of the class body and
// before the body; `this.a = ...` and `a = ...` are the same entry.
class Fi {
  int c = m2();
  final int a;
  final int b;

  Fi(int v)
      : a = m3(),
        this.b = d()
            ? m4()
            : v {
    p('fixture.dart:10:3 Fi');
    t(5);
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var o = Fi(1);
  t(9);
}

int m2() {
  p('fixture.dart:27:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:33:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:39:5 m4');
  t(4);
  return 4;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_init_arg_field() {
  p('fixture.dart:47:6 flow_init_arg_field');
  final a = source();
  final u = 20;
  final r = Fi(a).b;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:55:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Fi(a).b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field': flow_init_arg_field, 'ctrl_1': ctrl_1};
