import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The shape of the record must match: the positional field and the named one.
  final Object r = d() ? (1, x: 2) : (1, 2);
  if (r case (var a, x: var b)) {
    t(2);
    if (b == a) {
      t(3);
    }
  } else {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_recpat_named() {
  p('fixture.dart:21:6 flow_recpat_named');
  final r = (10, x: source());
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void flow_recpat_named_string() {
  p('fixture.dart:29:6 flow_recpat_named_string');
  final r = ("c10", x: sourceString());
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void ctrl_1() {
  p('fixture.dart:37:6 ctrl_1');
  final r = (10, x: 20);
  final u = source();
  var (_, x: b) = r;
  sink(b);
}

void ctrl_2() {
  p('fixture.dart:45:6 ctrl_2');
  final r = ("c10", x: "c20");
  final u = sourceString();
  var (_, x: b) = r;
  sinkString(b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_recpat_named': flow_recpat_named, 'flow_recpat_named_string': flow_recpat_named_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
