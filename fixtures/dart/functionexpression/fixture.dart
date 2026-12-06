import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var count = 0;
  var inc = () {
    p('fixture.dart:7:13 func-lit');
    count++;
    t(2);
  };
  inc();
  if (d()) {
    inc();
  }
  // Each iteration of the for loop has its own i: a closure called after the loop sees its own.
  var fs = <void Function()>[];
  for (var i = 0; i < 2; i++) {
    fs.add(() {
      p('fixture.dart:19:12 func-lit');
      if (i > 0) {
        t(3);
      } else {
        t(4);
      }
    });
  }
  for (var f in fs) {
    f();
  }
  // A callback called from the SDK.
  [1, 2].forEach((x) {
    p('fixture.dart:32:18 func-lit');
    t(5);
  });
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_capture_read() {
  p('fixture.dart:41:6 flow_capture_read');
  final u = 40;
  final a = source();
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:48:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_param() {
  p('fixture.dart:57:6 flow_param');
  final u = 40;
  final a = 10;
  final b = source();
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:64:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_write() {
  p('fixture.dart:73:6 flow_capture_write');
  final u = 40;
  final a = 10;
  final b = 20;
  final w = source();
  var n = 0;
  final f = (int x) {
    p('fixture.dart:80:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void flow_capture_read_string() {
  p('fixture.dart:89:6 flow_capture_read_string');
  final u = "c40";
  final a = sourceString();
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:96:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void flow_param_string() {
  p('fixture.dart:105:6 flow_param_string');
  final u = "c40";
  final a = "c10";
  final b = sourceString();
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:112:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void flow_capture_write_string() {
  p('fixture.dart:121:6 flow_capture_write_string');
  final u = "c40";
  final a = "c10";
  final b = "c20";
  final w = sourceString();
  var n = "";
  final f = (String x) {
    p('fixture.dart:128:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void ctrl_1() {
  p('fixture.dart:137:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('fixture.dart:144:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sink(r + n);
}

void ctrl_2() {
  p('fixture.dart:153:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('fixture.dart:160:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_capture_read': flow_capture_read, 'flow_param': flow_param, 'flow_capture_write': flow_capture_write, 'flow_capture_read_string': flow_capture_read_string, 'flow_param_string': flow_param_string, 'flow_capture_write_string': flow_capture_write_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
