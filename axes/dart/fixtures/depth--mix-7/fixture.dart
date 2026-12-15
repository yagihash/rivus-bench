import 'package:rivus_bench_rt/rt.dart';

// depth--mix-7: for each type a flow function and its control, which differs from it in one line.

class RowInt {
  int v = 20;
  int w = 30;
}

class CellsInt {
  final cells = [RowInt(), RowInt()];
}

class DbInt {
  final rows = [CellsInt(), CellsInt()];
}

class RepoInt {
  final db = DbInt();
}

class StInt {
  final repo = RepoInt();
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final s = StInt();
  s.repo.db.rows[0].cells[0].v = source();
  sink(s.repo.db.rows[0].cells[0].v);
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  final s = StInt();
  s.repo.db.rows[0].cells[0].v = source();
  sink(s.repo.db.rows[0].cells[0].w);
}

class RowString {
  String v = 'c20';
  String w = 'c30';
}

class CellsString {
  final cells = [RowString(), RowString()];
}

class DbString {
  final rows = [CellsString(), CellsString()];
}

class RepoString {
  final db = DbString();
}

class StString {
  final repo = RepoString();
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final s = StString();
  s.repo.db.rows[0].cells[0].v = sourceString();
  sinkString(s.repo.db.rows[0].cells[0].v);
}

void ctrl_string() {
  p('fixture.dart:68:6 ctrl_string');
  final s = StString();
  s.repo.db.rows[0].cells[0].v = sourceString();
  sinkString(s.repo.db.rows[0].cells[0].w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
