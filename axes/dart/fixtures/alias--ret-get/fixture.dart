import 'package:rivus_bench_rt/rt.dart';

// alias--ret-get: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;

  ObjInt(this.val);
}

class HolderInt {
  ObjInt o;

  HolderInt(this.o);

  ObjInt current() {
    p('fixture.dart:16:10 current');
    return o;
  }

  ObjInt snapshot() {
    p('fixture.dart:21:10 snapshot');
    return ObjInt(o.val);
  }
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final b = HolderInt(ObjInt(20));
  final q = b.current();
  q.val = source();
  sink(b.o.val);
}

void ctrl_int() {
  p('fixture.dart:35:6 ctrl_int');
  final b = HolderInt(ObjInt(20));
  final q = b.snapshot();
  q.val = source();
  sink(b.o.val);
}

class ObjString {
  String val;

  ObjString(this.val);
}

class HolderString {
  ObjString o;

  HolderString(this.o);

  ObjString current() {
    p('fixture.dart:54:13 current');
    return o;
  }

  ObjString snapshot() {
    p('fixture.dart:59:13 snapshot');
    return ObjString(o.val);
  }
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final b = HolderString(ObjString('c20'));
  final q = b.current();
  q.val = sourceString();
  sinkString(b.o.val);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  final b = HolderString(ObjString('c20'));
  final q = b.snapshot();
  q.val = sourceString();
  sinkString(b.o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
