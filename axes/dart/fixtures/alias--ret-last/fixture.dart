import 'package:rivus_bench_rt/rt.dart';

// alias--ret-last: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int a;

  ObjInt(this.a);
}

class ItemsInt {
  final List<ObjInt> xs;

  ItemsInt(this.xs);

  ObjInt first() {
    p('fixture.dart:16:10 ItemsInt.first');
    return xs.first;
  }

  ObjInt last() {
    p('fixture.dart:21:10 ItemsInt.last');
    return xs.last;
  }
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final h = ItemsInt([ObjInt(20), ObjInt(30)]);
  h.last().a = source();
  sink(h.xs[1].a);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final h = ItemsInt([ObjInt(20), ObjInt(30)]);
  h.first().a = source();
  sink(h.xs[1].a);
}

class ObjString {
  String a;

  ObjString(this.a);
}

class ItemsString {
  final List<ObjString> xs;

  ItemsString(this.xs);

  ObjString first() {
    p('fixture.dart:52:13 ItemsString.first');
    return xs.first;
  }

  ObjString last() {
    p('fixture.dart:57:13 ItemsString.last');
    return xs.last;
  }
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final h = ItemsString([ObjString('c20'), ObjString('c30')]);
  h.last().a = sourceString();
  sinkString(h.xs[1].a);
}

void ctrl_string() {
  p('fixture.dart:70:6 ctrl_string');
  final h = ItemsString([ObjString('c20'), ObjString('c30')]);
  h.first().a = sourceString();
  sinkString(h.xs[1].a);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
