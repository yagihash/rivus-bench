import '../../../harness/rt/dart/rt.dart';

// A constructor with this(...) has no initializer list of its own and no body: its argument
// is evaluated, then the target constructor runs its list and its body. this(...) without a
// name redirects to the unnamed constructor, this.named(...) to a named one.
class Rc {
  final int a;
  final int b;

  Rc(int v)
      : this.named(
          m2(),
          v);

  Rc.named(int x, int y)
      : a = m3(),
        b = x + y {
    p('fixture.dart:15:6 Rc.named');
    t(4);
  }
}

// The unnamed target has a body, so that the call of this(...) is observed.
class Rd {
  final int a;

  Rd(int x)
      : a = x {
    p('fixture.dart:27:3 Rd');
    t(6);
  }

  Rd.again(int v)
      : this(
          m5() + v);
}

void fixture() {
  p('fixture.dart:38:6 fixture');
  t(1);
  var o = Rc(1);
  if (d()) {
    var r = Rd.again(2);
  }
  t(9);
}

int m2() {
  p('fixture.dart:48:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:54:5 m3');
  t(3);
  return 3;
}

int m5() {
  p('fixture.dart:60:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_redirect_arg_field() {
  p('fixture.dart:68:6 flow_redirect_arg_field');
  final a = source();
  final u = 20;
  final r = Rc(a).b;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:76:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Rc(a).b;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field': flow_redirect_arg_field, 'ctrl_1': ctrl_1};
