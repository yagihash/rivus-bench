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

void fixture() {
  p('fixture.dart:52:6 fixture');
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
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_extension_method_arg {
  int v = 0;
}

extension BxExtflow_extension_method_arg on Bxflow_extension_method_arg {
  int add(int by) {
    p('fixture.dart:75:7 BxExtflow_extension_method_arg.add');
    return v + by;
  }
}

void flow_extension_method_arg() {
  p('fixture.dart:81:6 flow_extension_method_arg');
  final a = source();
  final u = 20;
  final b = Bxflow_extension_method_arg();
  final r = b.add(a);
  sink(r);
}

class Bxflow_extension_method_arg_string {
  String v = "";
}

extension BxExtflow_extension_method_arg_string on Bxflow_extension_method_arg_string {
  String add(String by) {
    p('fixture.dart:95:10 BxExtflow_extension_method_arg_string.add');
    return v + by;
  }
}

void flow_extension_method_arg_string() {
  p('fixture.dart:101:6 flow_extension_method_arg_string');
  final a = sourceString();
  final u = "c20";
  final b = Bxflow_extension_method_arg_string();
  final r = b.add(a);
  sinkString(r);
}

class Bxctrl_1 {
  int v = 0;
}

extension BxExtctrl_1 on Bxctrl_1 {
  int add(int by) {
    p('fixture.dart:115:7 BxExtctrl_1.add');
    return v + by;
  }
}

void ctrl_1() {
  p('fixture.dart:121:6 ctrl_1');
  final a = 10;
  final u = source();
  final b = Bxctrl_1();
  final r = b.add(a);
  sink(r);
}

class Bxctrl_2 {
  String v = "";
}

extension BxExtctrl_2 on Bxctrl_2 {
  String add(String by) {
    p('fixture.dart:135:10 BxExtctrl_2.add');
    return v + by;
  }
}

void ctrl_2() {
  p('fixture.dart:141:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final b = Bxctrl_2();
  final r = b.add(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_extension_method_arg': flow_extension_method_arg, 'flow_extension_method_arg_string': flow_extension_method_arg_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
