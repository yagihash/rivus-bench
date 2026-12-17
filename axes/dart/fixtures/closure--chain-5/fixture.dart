import 'package:rivus_bench_rt/rt.dart';

// closure--chain-5: for each type a flow function and its control, which differs from it in one line.

class FinInt {
  int Function() f;
  FinInt(this.f);
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:15:20 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:19:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:24:9 func-lit');
    g();
    return f1();
  };
  final f2 = s.f;
  s.f = () {
    p('fixture.dart:30:9 func-lit');
    g();
    return f2();
  };
  final f3 = s.f;
  s.f = () {
    p('fixture.dart:36:9 func-lit');
    g();
    return f3();
  };
  final f4 = s.f;
  s.f = () {
    p('fixture.dart:42:9 func-lit');
    g();
    return f4();
  };
  sink(s.f());
}

void ctrl_int() {
  p('fixture.dart:50:6 ctrl_int');
  final v = source();
  final k = 20;
  final u = 30;
  final s = FinInt(() {
    p('fixture.dart:55:20 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:59:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:64:9 func-lit');
    g();
    return f1();
  };
  final f2 = s.f;
  s.f = () {
    p('fixture.dart:70:9 func-lit');
    g();
    return f2();
  };
  final f3 = s.f;
  s.f = () {
    p('fixture.dart:76:9 func-lit');
    g();
    return f3();
  };
  final f4 = s.f;
  s.f = () {
    p('fixture.dart:82:9 func-lit');
    g();
    return f4();
  };
  sink(s.f());
}

class FinString {
  String Function() f;
  FinString(this.f);
}

void flow_string() {
  p('fixture.dart:95:6 flow_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:100:23 func-lit');
    return v;
  });
  final g = () {
    p('fixture.dart:104:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:109:9 func-lit');
    g();
    return f1();
  };
  final f2 = s.f;
  s.f = () {
    p('fixture.dart:115:9 func-lit');
    g();
    return f2();
  };
  final f3 = s.f;
  s.f = () {
    p('fixture.dart:121:9 func-lit');
    g();
    return f3();
  };
  final f4 = s.f;
  s.f = () {
    p('fixture.dart:127:9 func-lit');
    g();
    return f4();
  };
  sinkString(s.f());
}

void ctrl_string() {
  p('fixture.dart:135:6 ctrl_string');
  final v = sourceString();
  final k = 'c20';
  final u = 'c30';
  final s = FinString(() {
    p('fixture.dart:140:23 func-lit');
    return k;
  });
  final g = () {
    p('fixture.dart:144:13 func-lit');
    return u;
  };
  final f1 = s.f;
  s.f = () {
    p('fixture.dart:149:9 func-lit');
    g();
    return f1();
  };
  final f2 = s.f;
  s.f = () {
    p('fixture.dart:155:9 func-lit');
    g();
    return f2();
  };
  final f3 = s.f;
  s.f = () {
    p('fixture.dart:161:9 func-lit');
    g();
    return f3();
  };
  final f4 = s.f;
  s.f = () {
    p('fixture.dart:167:9 func-lit');
    g();
    return f4();
  };
  sinkString(s.f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
