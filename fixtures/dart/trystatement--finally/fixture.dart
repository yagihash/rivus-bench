import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } finally {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_finally_try() {
  p('fixture.dart:20:6 flow_finally_try');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = source();
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_finally() {
  p('fixture.dart:42:6 flow_finally_finally');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = source();
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_thrown() {
  p('fixture.dart:64:6 flow_finally_thrown');
  var x = source();
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_cond() {
  p('fixture.dart:86:6 flow_finally_cond');
  var x = 10;
  final c = source();
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_try_string() {
  p('fixture.dart:108:6 flow_finally_try_string');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = sourceString();
    } finally {
      if (d()) {
        x = "c30";
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sinkString(x);
}

void flow_finally_finally_string() {
  p('fixture.dart:130:6 flow_finally_finally_string');
  var x = "c10";
  final c = 40;
  final u = "c50";
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = "c20";
    } finally {
      if (d()) {
        x = sourceString();
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sinkString(x);
}

void flow_finally_thrown_string() {
  p('fixture.dart:152:6 flow_finally_thrown_string');
  var x = sourceString();
  final c = 40;
  final u = "c50";
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = "c20";
    } finally {
      if (d()) {
        x = "c30";
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sinkString(x);
}

void flow_finally_cond_string() {
  p('fixture.dart:174:6 flow_finally_cond_string');
  var x = "c10";
  final c = source();
  final u = "c50";
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = "c20";
    } finally {
      if (d()) {
        x = "c30";
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:196:6 ctrl_1');
  var x = 10;
  final c = 40;
  final u = source();
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:218:6 ctrl_2');
  var x = "c10";
  final c = 40;
  final u = sourceString();
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = "c20";
    } finally {
      if (d()) {
        x = "c30";
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_finally_try': flow_finally_try, 'flow_finally_finally': flow_finally_finally, 'flow_finally_thrown': flow_finally_thrown, 'flow_finally_cond': flow_finally_cond, 'flow_finally_try_string': flow_finally_try_string, 'flow_finally_finally_string': flow_finally_finally_string, 'flow_finally_thrown_string': flow_finally_thrown_string, 'flow_finally_cond_string': flow_finally_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};
