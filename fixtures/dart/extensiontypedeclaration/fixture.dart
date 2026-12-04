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

  int get plusOne => v + 1; // @p 21-26 fixture.dart:32:11 BoxExt.plusOne
}

class Sub extends Box {}

// The on type decides which extension member a call reaches: the static type of the receiver.
extension SubExt on Sub {
  int thrice() {
    p('fixture.dart:39:7 SubExt.thrice');
    t(6);
    return v * 30;
  }

  // Only SubExt has this member: it is reachable through a receiver of static type Sub.
  int addSub(int by) {
    p('fixture.dart:46:7 SubExt.addSub');
    return v + by;
  }
}

// An extension type is its representation at run time; its members are chosen by the static type.
extension type Meters(int n) implements int {
  int doubled() {
    p('fixture.dart:54:7 Meters.doubled');
    t(5);
    return n * 2;
  }
}

void fixture() {
  p('fixture.dart:61:6 fixture');
  t(1);
  final b = Box();
  // The instance twice wins; thrice() and plusOne are found in the extension.
  final x = b.twice;
  final y = d() ? b.thrice() : b.plusOne;
  final w = b.add(2);
  // Same member name on two on types: the static type of the receiver picks the extension.
  final Sub s = Sub();
  final Box asBox = s;
  final p = s.thrice();
  final q = asBox.thrice();
  final m = Meters(2);
  final z = m.doubled();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_extension_type_arg() {
  p('fixture.dart:81:6 flow_extension_type_arg');
  final a = source();
  final u = 20;
  final m = Meters(a);
  final r = m.doubled();
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:90:6 ctrl_1');
  final a = 10;
  final u = source();
  final m = Meters(a);
  final r = m.doubled();
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg': flow_extension_type_arg, 'ctrl_1': ctrl_1};
