import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Dot {
  final int n;

  factory Dot(int n) = Dot._;
  factory Dot.big(int n) = Dot.named;

  Dot._(this.n) {
    p('fixture.dart:12:7 Dot._');
    t(2);
  }

  Dot.named(this.n) {
    p('fixture.dart:17:7 Dot.named');
    t(3);
  }
}

void fixture() {
  p('fixture.dart:23:6 fixture');
  t(1);
  var a = Dot(1);
  if (d()) {
    a = Dot.big(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_redirect_arg_field() {
  p('fixture.dart:35:6 flow_redirect_arg_field');
  final a = source();
  final u = 20;
  final r = Dot(a).n;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:43:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Dot(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field': flow_redirect_arg_field, 'ctrl_1': ctrl_1};
