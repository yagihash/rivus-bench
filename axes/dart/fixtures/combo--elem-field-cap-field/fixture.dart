import 'package:rivus_bench_rt/rt.dart';

// combo--elem-field-cap-field: for each type a flow function and its control, which differs from it in one line.

class CvInt {
  int a = 20;
  int b = 30;
}

class HoldInt {
  final int Function() f;
  HoldInt(this.f);
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final c = CvInt()..a = source();
  final hs = [
    HoldInt(() {
      p('fixture.dart:19:13 func-lit');
      return c.a;
    }),
  ];
  sink(hs[0].f());
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final c = CvInt()..a = source();
  final hs = [
    HoldInt(() {
      p('fixture.dart:31:13 func-lit');
      return c.b;
    }),
  ];
  sink(hs[0].f());
}

class CvString {
  String a = 'c20';
  String b = 'c30';
}

class HoldString {
  final String Function() f;
  HoldString(this.f);
}

void flow_string() {
  p('fixture.dart:49:6 flow_string');
  final c = CvString()..a = sourceString();
  final hs = [
    HoldString(() {
      p('fixture.dart:53:16 func-lit');
      return c.a;
    }),
  ];
  sinkString(hs[0].f());
}

void ctrl_string() {
  p('fixture.dart:61:6 ctrl_string');
  final c = CvString()..a = sourceString();
  final hs = [
    HoldString(() {
      p('fixture.dart:65:16 func-lit');
      return c.b;
    }),
  ];
  sinkString(hs[0].f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
