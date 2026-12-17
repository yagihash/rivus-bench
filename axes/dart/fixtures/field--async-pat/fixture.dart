import 'package:rivus_bench_rt/rt.dart';

// field--async-pat: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int v;
  ItmInt(this.v);
}

class BagInt {
  final List<ItmInt> items;
  final int n;
  BagInt(this.items, this.n);
}

class WrapInt {
  final BagInt inner;
  WrapInt(this.inner);
}

Future<void> flow_int() async {
  p('fixture.dart:21:14 flow_int');
  final a = ItmInt(source());
  final b = WrapInt(BagInt([ItmInt(20)], 30));
  Future<void> body(ItmInt a, WrapInt b) async {
    p('fixture.dart:25:16 body');
    final WrapInt(:inner) = b;
    sink(a.v);
  }
  await body(a, b);
}

Future<void> ctrl_int() async {
  p('fixture.dart:33:14 ctrl_int');
  final a = ItmInt(source());
  final b = WrapInt(BagInt([ItmInt(20)], 30));
  Future<void> body(ItmInt a, WrapInt b) async {
    p('fixture.dart:37:16 body');
    final WrapInt(:inner) = b;
    sink(inner.items[0].v);
  }
  await body(a, b);
}

class ItmString {
  final String v;
  ItmString(this.v);
}

class BagString {
  final List<ItmString> items;
  final String n;
  BagString(this.items, this.n);
}

class WrapString {
  final BagString inner;
  WrapString(this.inner);
}

Future<void> flow_string() async {
  p('fixture.dart:61:14 flow_string');
  final a = ItmString(sourceString());
  final b = WrapString(BagString([ItmString('c20')], 'c30'));
  Future<void> body(ItmString a, WrapString b) async {
    p('fixture.dart:65:16 body');
    final WrapString(:inner) = b;
    sinkString(a.v);
  }
  await body(a, b);
}

Future<void> ctrl_string() async {
  p('fixture.dart:73:14 ctrl_string');
  final a = ItmString(sourceString());
  final b = WrapString(BagString([ItmString('c20')], 'c30'));
  Future<void> body(ItmString a, WrapString b) async {
    p('fixture.dart:77:16 body');
    final WrapString(:inner) = b;
    sinkString(inner.items[0].v);
  }
  await body(a, b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
