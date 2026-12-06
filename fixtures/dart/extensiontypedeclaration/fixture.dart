import 'package:rivus_bench_rt/rt.dart';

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

extension type Mtflow_extension_type_arg(int n) implements int {
  int doubled() {
    p('fixture.dart:82:7 Mtflow_extension_type_arg.doubled');
    return n + n;
  }
}

void flow_extension_type_arg() {
  p('fixture.dart:88:6 flow_extension_type_arg');
  final a = source();
  final u = 20;
  final m = Mtflow_extension_type_arg(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtflow_extension_type_arg_string(String n) implements String {
  String doubled() {
    p('fixture.dart:98:10 Mtflow_extension_type_arg_string.doubled');
    return n + n;
  }
}

void flow_extension_type_arg_string() {
  p('fixture.dart:104:6 flow_extension_type_arg_string');
  final a = sourceString();
  final u = "c20";
  final m = Mtflow_extension_type_arg_string(a);
  final r = m.doubled();
  sinkString(r);
}

extension type Mtctrl_1(int n) implements int {
  int doubled() {
    p('fixture.dart:114:7 Mtctrl_1.doubled');
    return n + n;
  }
}

void ctrl_1() {
  p('fixture.dart:120:6 ctrl_1');
  final a = 10;
  final u = source();
  final m = Mtctrl_1(a);
  final r = m.doubled();
  sink(r);
}

extension type Mtctrl_2(String n) implements String {
  String doubled() {
    p('fixture.dart:130:10 Mtctrl_2.doubled');
    return n + n;
  }
}

void ctrl_2() {
  p('fixture.dart:136:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final m = Mtctrl_2(a);
  final r = m.doubled();
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_type_arg': flow_extension_type_arg, 'flow_extension_type_arg_string': flow_extension_type_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
