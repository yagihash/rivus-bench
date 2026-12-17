import 'package:rivus_bench_rt/rt.dart';

// field--async-later: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int v;
  ItmInt(this.v);
}

class BagInt {
  final List<ItmInt> items;
  final int n;
  BagInt(this.items, this.n);
}

Future<void> flow_int() async {
  p('fixture.dart:16:14 flow_int');
  final a = ItmInt(source());
  final b = BagInt([ItmInt(20)], 30);
  Future<void> body(ItmInt a, BagInt b) async {
    p('fixture.dart:20:16 body');
    sink(a.v);
  }
  final fut = body(a, b);
  await fut;
}

Future<void> ctrl_int() async {
  p('fixture.dart:28:14 ctrl_int');
  final a = ItmInt(source());
  final b = BagInt([ItmInt(20)], 30);
  Future<void> body(ItmInt a, BagInt b) async {
    p('fixture.dart:32:16 body');
    sink(b.items[0].v);
  }
  final fut = body(a, b);
  await fut;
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

Future<void> flow_string() async {
  p('fixture.dart:51:14 flow_string');
  final a = ItmString(sourceString());
  final b = BagString([ItmString('c20')], 'c30');
  Future<void> body(ItmString a, BagString b) async {
    p('fixture.dart:55:16 body');
    sinkString(a.v);
  }
  final fut = body(a, b);
  await fut;
}

Future<void> ctrl_string() async {
  p('fixture.dart:63:14 ctrl_string');
  final a = ItmString(sourceString());
  final b = BagString([ItmString('c20')], 'c30');
  Future<void> body(ItmString a, BagString b) async {
    p('fixture.dart:67:16 body');
    sinkString(b.items[0].v);
  }
  final fut = body(a, b);
  await fut;
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
