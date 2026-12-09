import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_to_upper_case() {
  p('fixture.dart:11:6 flow_to_upper_case');
  var s = sourceString();
  var r = s.toUpperCase();
  sinkString(r);
}

void ctrl_1_to_upper_case() {
  p('fixture.dart:18:6 ctrl_1_to_upper_case');
  var s = "c10";
  var r = s.toUpperCase();
  sinkString(r);
}

void flow_to_lower_case() {
  p('fixture.dart:25:6 flow_to_lower_case');
  var s = sourceString();
  var r = s.toLowerCase();
  sinkString(r);
}

void ctrl_1_to_lower_case() {
  p('fixture.dart:32:6 ctrl_1_to_lower_case');
  var s = "c10";
  var r = s.toLowerCase();
  sinkString(r);
}

void flow_trim() {
  p('fixture.dart:39:6 flow_trim');
  var s = sourceString();
  var r = s.trim();
  sinkString(r);
}

void ctrl_1_trim() {
  p('fixture.dart:46:6 ctrl_1_trim');
  var s = "c10";
  var r = s.trim();
  sinkString(r);
}

void flow_substring() {
  p('fixture.dart:53:6 flow_substring');
  var s = sourceString();
  var r = s.substring(0, s.length ~/ 2);
  sinkString(r);
}

void ctrl_1_substring() {
  p('fixture.dart:60:6 ctrl_1_substring');
  var s = "c10";
  var r = s.substring(0, s.length ~/ 2);
  sinkString(r);
}

void flow_replace_all_s() {
  p('fixture.dart:67:6 flow_replace_all_s');
  var s = sourceString();
  var r = s.replaceAll('r', 'R');
  sinkString(r);
}

void ctrl_1_replace_all_s() {
  p('fixture.dart:74:6 ctrl_1_replace_all_s');
  var s = "c10";
  var r = s.replaceAll('r', 'R');
  sinkString(r);
}

void flow_replace_all_new() {
  p('fixture.dart:81:6 flow_replace_all_new');
  var s = sourceString();
  var r = 'abc'.replaceAll('b', s);
  sinkString(r);
}

void ctrl_1_replace_all_new() {
  p('fixture.dart:88:6 ctrl_1_replace_all_new');
  var s = "c10";
  var r = 'abc'.replaceAll('b', s);
  sinkString(r);
}

void flow_replace_all_old() {
  p('fixture.dart:95:6 flow_replace_all_old');
  var s = sourceString();
  var r = 'abc'.replaceAll(s, 'x');
  sinkString(r);
}

void ctrl_1_replace_all_old() {
  p('fixture.dart:102:6 ctrl_1_replace_all_old');
  var s = "c10";
  var r = 'abc'.replaceAll(s, 'x');
  sinkString(r);
}

void flow_split() {
  p('fixture.dart:109:6 flow_split');
  var s = sourceString();
  var r = s.split('-').first;
  sinkString(r);
}

void ctrl_1_split() {
  p('fixture.dart:116:6 ctrl_1_split');
  var s = "c10";
  var r = s.split('-').first;
  sinkString(r);
}

void flow_join_elem() {
  p('fixture.dart:123:6 flow_join_elem');
  var s = sourceString();
  var r = [s].join(',');
  sinkString(r);
}

void ctrl_1_join_elem() {
  p('fixture.dart:130:6 ctrl_1_join_elem');
  var s = "c10";
  var r = [s].join(',');
  sinkString(r);
}

void flow_join_sep() {
  p('fixture.dart:137:6 flow_join_sep');
  var s = sourceString();
  var r = ['a'].join(s);
  sinkString(r);
}

void ctrl_1_join_sep() {
  p('fixture.dart:144:6 ctrl_1_join_sep');
  var s = "c10";
  var r = ['a'].join(s);
  sinkString(r);
}

void flow_pad_left() {
  p('fixture.dart:151:6 flow_pad_left');
  var s = sourceString();
  var r = s.padLeft(20);
  sinkString(r);
}

void ctrl_1_pad_left() {
  p('fixture.dart:158:6 ctrl_1_pad_left');
  var s = "c10";
  var r = s.padLeft(20);
  sinkString(r);
}

void flow_repeat() {
  p('fixture.dart:165:6 flow_repeat');
  var s = sourceString();
  var r = s * 20;
  sinkString(r);
}

void ctrl_1_repeat() {
  p('fixture.dart:172:6 ctrl_1_repeat');
  var s = "c10";
  var r = s * 20;
  sinkString(r);
}

void flow_starts_with() {
  p('fixture.dart:179:6 flow_starts_with');
  var s = sourceString();
  var n = 0;
  if (s.startsWith('src')) {
    n = 1;
  }
  sink(n);
}

void ctrl_1_starts_with() {
  p('fixture.dart:189:6 ctrl_1_starts_with');
  var s = "c10";
  var n = 0;
  if (s.startsWith('src')) {
    n = 1;
  }
  sink(n);
}

void flow_index_of() {
  p('fixture.dart:199:6 flow_index_of');
  var s = sourceString();
  var n = s.indexOf('1');
  sink(n);
}

void ctrl_1_index_of() {
  p('fixture.dart:206:6 ctrl_1_index_of');
  var s = "c10";
  var n = s.indexOf('1');
  sink(n);
}

void flow_length() {
  p('fixture.dart:213:6 flow_length');
  var s = sourceString();
  var n = s.length;
  sink(n);
}

void ctrl_1_length() {
  p('fixture.dart:220:6 ctrl_1_length');
  var s = "c10";
  var n = s.length;
  sink(n);
}

final Map<String, dynamic Function()> flowVariants = {'flow_to_upper_case': flow_to_upper_case, 'ctrl_1_to_upper_case': ctrl_1_to_upper_case, 'flow_to_lower_case': flow_to_lower_case, 'ctrl_1_to_lower_case': ctrl_1_to_lower_case, 'flow_trim': flow_trim, 'ctrl_1_trim': ctrl_1_trim, 'flow_substring': flow_substring, 'ctrl_1_substring': ctrl_1_substring, 'flow_replace_all_s': flow_replace_all_s, 'ctrl_1_replace_all_s': ctrl_1_replace_all_s, 'flow_replace_all_new': flow_replace_all_new, 'ctrl_1_replace_all_new': ctrl_1_replace_all_new, 'flow_replace_all_old': flow_replace_all_old, 'ctrl_1_replace_all_old': ctrl_1_replace_all_old, 'flow_split': flow_split, 'ctrl_1_split': ctrl_1_split, 'flow_join_elem': flow_join_elem, 'ctrl_1_join_elem': ctrl_1_join_elem, 'flow_join_sep': flow_join_sep, 'ctrl_1_join_sep': ctrl_1_join_sep, 'flow_pad_left': flow_pad_left, 'ctrl_1_pad_left': ctrl_1_pad_left, 'flow_repeat': flow_repeat, 'ctrl_1_repeat': ctrl_1_repeat, 'flow_starts_with': flow_starts_with, 'ctrl_1_starts_with': ctrl_1_starts_with, 'flow_index_of': flow_index_of, 'ctrl_1_index_of': ctrl_1_index_of, 'flow_length': flow_length, 'ctrl_1_length': ctrl_1_length};
