import 'package:rivus_bench_rt/rt.dart';

// alias--ret-ensure: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int a;

  ObjInt(this.a);
}

class TableInt {
  final Map<String, ObjInt> m;

  TableInt(this.m);

  ObjInt ensure(String k) {
    p('fixture.dart:16:10 TableInt.ensure');
    return m[k] ??= ObjInt(20);
  }
}

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final h = TableInt({'b': ObjInt(30)});
  h.ensure('a').a = source();
  h.ensure('a');
  sink(h.m['a']!.a);
}

void ctrl_int() {
  p('fixture.dart:30:6 ctrl_int');
  final h = TableInt({'b': ObjInt(30)});
  h.ensure('b').a = source();
  h.ensure('a');
  sink(h.m['a']!.a);
}

class ObjString {
  String a;

  ObjString(this.a);
}

class TableString {
  final Map<String, ObjString> m;

  TableString(this.m);

  ObjString ensure(String k) {
    p('fixture.dart:49:13 TableString.ensure');
    return m[k] ??= ObjString('c20');
  }
}

void flow_string() {
  p('fixture.dart:55:6 flow_string');
  final h = TableString({'b': ObjString('c30')});
  h.ensure('a').a = sourceString();
  h.ensure('a');
  sinkString(h.m['a']!.a);
}

void ctrl_string() {
  p('fixture.dart:63:6 ctrl_string');
  final h = TableString({'b': ObjString('c30')});
  h.ensure('b').a = sourceString();
  h.ensure('a');
  sinkString(h.m['a']!.a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
