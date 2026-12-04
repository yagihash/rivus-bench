import '../../../harness/rt/dart/rt.dart';

class Box {
  int v = 1;

  // An instance getter wins over an extension member of the same name.
  int get twice {
    p('fixture.dart:7:11 Box.twice');
    t(2);
    return v * 2;
  }
}

extension BoxExt on Box {
  int get twice {
    p('fixture.dart:15:11 BoxExt.twice');
    t(3);
    return v * 3;
  }

  int thrice() {
    p('fixture.dart:21:7 BoxExt.thrice');
    t(4);
    return v * 3;
  }

  int add(int by) {
    p('fixture.dart:27:7 BoxExt.add');
    return v + by;
  }

  int get plusOne => (p('fixture.dart:32:11 BoxExt.plusOne'), v + 1).$2;
}

void fixture() {
  p('fixture.dart:35:6 fixture');
  t(1);
  final b = Box();
  // The instance twice wins; thrice() and plusOne are found in the extension.
  final x = b.twice;
  final y = d() ? b.thrice() : b.plusOne;
  final w = b.add(2);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_extension_method_arg() {
  p('fixture.dart:48:6 flow_extension_method_arg');
  final a = source();
  final u = 20;
  final b = Box();
  final r = b.add(a);
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:57:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Box();
  final r = b.add(a);
  sink(r);
}
