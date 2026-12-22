import 'package:rivus_bench_rt/rt.dart';

// alias--ret-getter: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int val;
  ObjInt(this.val);
}

class HolderInt {
  final ObjInt _o;

  HolderInt(this._o);

  ObjInt get current {
    p('fixture.dart:15:14 HolderInt.current');
    return _o;
  }

  ObjInt get snapshot {
    p('fixture.dart:20:14 HolderInt.snapshot');
    return ObjInt(_o.val);
  }
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final o = ObjInt(20);
  final b = HolderInt(o);
  final q = b.current;
  q.val = source();
  sink(o.val);
}

void ctrl_int() {
  p('fixture.dart:35:6 ctrl_int');
  final o = ObjInt(20);
  final b = HolderInt(o);
  final q = b.snapshot;
  q.val = source();
  sink(o.val);
}

class ObjString {
  String val;
  ObjString(this.val);
}

class HolderString {
  final ObjString _o;

  HolderString(this._o);

  ObjString get current {
    p('fixture.dart:54:17 HolderString.current');
    return _o;
  }

  ObjString get snapshot {
    p('fixture.dart:59:17 HolderString.snapshot');
    return ObjString(_o.val);
  }
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final o = ObjString('c20');
  final b = HolderString(o);
  final q = b.current;
  q.val = sourceString();
  sinkString(o.val);
}

void ctrl_string() {
  p('fixture.dart:74:6 ctrl_string');
  final o = ObjString('c20');
  final b = HolderString(o);
  final q = b.snapshot;
  q.val = sourceString();
  sinkString(o.val);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
