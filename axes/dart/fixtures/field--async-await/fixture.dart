import 'package:rivus_bench_rt/rt.dart';

// field--async-await: for each type a flow function and its control, which differs from it in one line.

class PrInt {
  final int v;
  PrInt(this.v);
}

class CfgInt {
  final PrInt p;
  final int n;
  CfgInt(this.p, this.n);
}

Future<void> flow_int() async {
  p('fixture.dart:16:14 flow_int');
  final a = source();
  final b = CfgInt(PrInt(20), 30);
  Future<void> body(int a, CfgInt b) async {
    p('fixture.dart:20:16 body');
    sink(a);
  }
  await body(a, b);
}

Future<void> ctrl_int() async {
  p('fixture.dart:27:14 ctrl_int');
  final a = source();
  final b = CfgInt(PrInt(20), 30);
  Future<void> body(int a, CfgInt b) async {
    p('fixture.dart:31:16 body');
    sink(b.p.v);
  }
  await body(a, b);
}

class PrString {
  final String v;
  PrString(this.v);
}

class CfgString {
  final PrString p;
  final String n;
  CfgString(this.p, this.n);
}

Future<void> flow_string() async {
  p('fixture.dart:49:14 flow_string');
  final a = sourceString();
  final b = CfgString(PrString('c20'), 'c30');
  Future<void> body(String a, CfgString b) async {
    p('fixture.dart:53:16 body');
    sinkString(a);
  }
  await body(a, b);
}

Future<void> ctrl_string() async {
  p('fixture.dart:60:14 ctrl_string');
  final a = sourceString();
  final b = CfgString(PrString('c20'), 'c30');
  Future<void> body(String a, CfgString b) async {
    p('fixture.dart:64:16 body');
    sinkString(b.p.v);
  }
  await body(a, b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
