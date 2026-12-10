import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_list_add_elem() {
  p('fixture.dart:11:6 flow_list_add_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_add_elem() {
  p('fixture.dart:20:6 ctrl_1_list_add_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[1];
  sinkString(r);
}

void flow_list_add_other() {
  p('fixture.dart:29:6 flow_list_add_other');
  var s = sourceString();
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_add_other() {
  p('fixture.dart:38:6 ctrl_1_list_add_other');
  var s = "c10";
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[0];
  sinkString(r);
}

void flow_list_addall_elem() {
  p('fixture.dart:47:6 flow_list_addall_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.addAll([s]);
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_addall_elem() {
  p('fixture.dart:56:6 ctrl_1_list_addall_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.addAll([s]);
  var r = xs[1];
  sinkString(r);
}

void flow_list_insert_elem() {
  p('fixture.dart:65:6 flow_list_insert_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.insert(0, s);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_insert_elem() {
  p('fixture.dart:74:6 ctrl_1_list_insert_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.insert(0, s);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removeat_elem() {
  p('fixture.dart:83:6 flow_list_removeat_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removeat_elem() {
  p('fixture.dart:92:6 ctrl_1_list_removeat_elem');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removeat_other() {
  p('fixture.dart:101:6 flow_list_removeat_other');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removeat_other() {
  p('fixture.dart:110:6 ctrl_1_list_removeat_other');
  var s = "c10";
  var xs = <String>[s, 'k'];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removelast_elem() {
  p('fixture.dart:119:6 flow_list_removelast_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.removeLast();
  sinkString(r);
}

void ctrl_1_list_removelast_elem() {
  p('fixture.dart:127:6 ctrl_1_list_removelast_elem');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.removeLast();
  sinkString(r);
}

void flow_list_sort_elem() {
  p('fixture.dart:135:6 flow_list_sort_elem');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_sort_elem() {
  p('fixture.dart:144:6 ctrl_1_list_sort_elem');
  var s = "c10";
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[1];
  sinkString(r);
}

void flow_list_sort_other() {
  p('fixture.dart:153:6 flow_list_sort_other');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_sort_other() {
  p('fixture.dart:162:6 ctrl_1_list_sort_other');
  var s = "c10";
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[0];
  sinkString(r);
}

void flow_list_sort_index() {
  p('fixture.dart:171:6 flow_list_sort_index');
  var s = sourceString();
  var xs = <String>[s, 'src5'];
  xs.sort();
  var n = xs.indexOf(s);
  sink(n);
}

void ctrl_1_list_sort_index() {
  p('fixture.dart:180:6 ctrl_1_list_sort_index');
  var s = "c10";
  var xs = <String>[s, 'src5'];
  xs.sort();
  var n = xs.indexOf(s);
  sink(n);
}

void flow_list_sublist_elem() {
  p('fixture.dart:189:6 flow_list_sublist_elem');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.sublist(1)[0];
  sinkString(r);
}

void ctrl_1_list_sublist_elem() {
  p('fixture.dart:197:6 ctrl_1_list_sublist_elem');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.sublist(1)[0];
  sinkString(r);
}

void flow_list_reversed_elem() {
  p('fixture.dart:205:6 flow_list_reversed_elem');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[1];
  sinkString(r);
}

void ctrl_1_list_reversed_elem() {
  p('fixture.dart:213:6 ctrl_1_list_reversed_elem');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[1];
  sinkString(r);
}

void flow_list_reversed_other() {
  p('fixture.dart:221:6 flow_list_reversed_other');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[0];
  sinkString(r);
}

void ctrl_1_list_reversed_other() {
  p('fixture.dart:229:6 ctrl_1_list_reversed_other');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[0];
  sinkString(r);
}

void flow_list_indexof_key() {
  p('fixture.dart:237:6 flow_list_indexof_key');
  var s = sourceString();
  var xs = <String>['a', s];
  var n = xs.indexOf(s);
  sink(n);
}

void ctrl_1_list_indexof_key() {
  p('fixture.dart:245:6 ctrl_1_list_indexof_key');
  var s = "c10";
  var xs = <String>['a', s];
  var n = xs.indexOf(s);
  sink(n);
}

void flow_list_contains_elem() {
  p('fixture.dart:253:6 flow_list_contains_elem');
  var s = sourceString();
  var xs = <String>[s];
  var n = xs.contains('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_list_contains_elem() {
  p('fixture.dart:261:6 ctrl_1_list_contains_elem');
  var s = "c10";
  var xs = <String>[s];
  var n = xs.contains('k') ? 1 : 0;
  sink(n);
}

void flow_list_from_elem() {
  p('fixture.dart:269:6 flow_list_from_elem');
  var s = sourceString();
  var xs = List<String>.from([s]);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_from_elem() {
  p('fixture.dart:277:6 ctrl_1_list_from_elem');
  var s = "c10";
  var xs = List<String>.from([s]);
  var r = xs[0];
  sinkString(r);
}

void flow_iterable_first_elem() {
  p('fixture.dart:285:6 flow_iterable_first_elem');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  var r = xs.first;
  sinkString(r);
}

void ctrl_1_iterable_first_elem() {
  p('fixture.dart:293:6 ctrl_1_iterable_first_elem');
  var s = "c10";
  var xs = <String>[s, 'a'];
  var r = xs.first;
  sinkString(r);
}

void flow_iterable_last_other() {
  p('fixture.dart:301:6 flow_iterable_last_other');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  var r = xs.last;
  sinkString(r);
}

void ctrl_1_iterable_last_other() {
  p('fixture.dart:309:6 ctrl_1_iterable_last_other');
  var s = "c10";
  var xs = <String>[s, 'a'];
  var r = xs.last;
  sinkString(r);
}

void flow_iterable_join_elem() {
  p('fixture.dart:317:6 flow_iterable_join_elem');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.join(',');
  sinkString(r);
}

void ctrl_1_iterable_join_elem() {
  p('fixture.dart:325:6 ctrl_1_iterable_join_elem');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.join(',');
  sinkString(r);
}

void flow_iterable_join_len() {
  p('fixture.dart:333:6 flow_iterable_join_len');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var n = xs.join(',').length;
  sink(n);
}

void ctrl_1_iterable_join_len() {
  p('fixture.dart:341:6 ctrl_1_iterable_join_len');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var n = xs.join(',').length;
  sink(n);
}

void flow_iterable_skip_elem() {
  p('fixture.dart:349:6 flow_iterable_skip_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  var it = xs.skip(1);
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_skip_elem() {
  p('fixture.dart:358:6 ctrl_1_iterable_skip_elem');
  var s = "c10";
  var xs = <String>['k', s];
  var it = xs.skip(1);
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_take_other() {
  p('fixture.dart:367:6 flow_iterable_take_other');
  var s = sourceString();
  var xs = <String>['k', s];
  var it = xs.take(1);
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_take_other() {
  p('fixture.dart:376:6 ctrl_1_iterable_take_other');
  var s = "c10";
  var xs = <String>['k', s];
  var it = xs.take(1);
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_followedby_elem() {
  p('fixture.dart:385:6 flow_iterable_followedby_elem');
  var s = sourceString();
  var xs = <String>['a'];
  var it = xs.followedBy([s]);
  var r = it.toList()[1];
  sinkString(r);
}

void ctrl_1_iterable_followedby_elem() {
  p('fixture.dart:394:6 ctrl_1_iterable_followedby_elem');
  var s = "c10";
  var xs = <String>['a'];
  var it = xs.followedBy([s]);
  var r = it.toList()[1];
  sinkString(r);
}

void flow_iterable_toset_elem() {
  p('fixture.dart:403:6 flow_iterable_toset_elem');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.toSet().first;
  sinkString(r);
}

void ctrl_1_iterable_toset_elem() {
  p('fixture.dart:411:6 ctrl_1_iterable_toset_elem');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.toSet().first;
  sinkString(r);
}

void flow_set_add_elem() {
  p('fixture.dart:419:6 flow_set_add_elem');
  var s = sourceString();
  var st = <String>{};
  st.add(s);
  var r = st.first;
  sinkString(r);
}

void ctrl_1_set_add_elem() {
  p('fixture.dart:428:6 ctrl_1_set_add_elem');
  var s = "c10";
  var st = <String>{};
  st.add(s);
  var r = st.first;
  sinkString(r);
}

void flow_set_contains_elem() {
  p('fixture.dart:437:6 flow_set_contains_elem');
  var s = sourceString();
  var st = <String>{s};
  var n = st.contains('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_set_contains_elem() {
  p('fixture.dart:445:6 ctrl_1_set_contains_elem');
  var s = "c10";
  var st = <String>{s};
  var n = st.contains('k') ? 1 : 0;
  sink(n);
}

void flow_set_union_elem() {
  p('fixture.dart:453:6 flow_set_union_elem');
  var s = sourceString();
  var st = <String>{'a'}.union({s});
  var r = st.toList()[1];
  sinkString(r);
}

void ctrl_1_set_union_elem() {
  p('fixture.dart:461:6 ctrl_1_set_union_elem');
  var s = "c10";
  var st = <String>{'a'}.union({s});
  var r = st.toList()[1];
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_add_elem': flow_list_add_elem, 'ctrl_1_list_add_elem': ctrl_1_list_add_elem, 'flow_list_add_other': flow_list_add_other, 'ctrl_1_list_add_other': ctrl_1_list_add_other, 'flow_list_addall_elem': flow_list_addall_elem, 'ctrl_1_list_addall_elem': ctrl_1_list_addall_elem, 'flow_list_insert_elem': flow_list_insert_elem, 'ctrl_1_list_insert_elem': ctrl_1_list_insert_elem, 'flow_list_removeat_elem': flow_list_removeat_elem, 'ctrl_1_list_removeat_elem': ctrl_1_list_removeat_elem, 'flow_list_removeat_other': flow_list_removeat_other, 'ctrl_1_list_removeat_other': ctrl_1_list_removeat_other, 'flow_list_removelast_elem': flow_list_removelast_elem, 'ctrl_1_list_removelast_elem': ctrl_1_list_removelast_elem, 'flow_list_sort_elem': flow_list_sort_elem, 'ctrl_1_list_sort_elem': ctrl_1_list_sort_elem, 'flow_list_sort_other': flow_list_sort_other, 'ctrl_1_list_sort_other': ctrl_1_list_sort_other, 'flow_list_sort_index': flow_list_sort_index, 'ctrl_1_list_sort_index': ctrl_1_list_sort_index, 'flow_list_sublist_elem': flow_list_sublist_elem, 'ctrl_1_list_sublist_elem': ctrl_1_list_sublist_elem, 'flow_list_reversed_elem': flow_list_reversed_elem, 'ctrl_1_list_reversed_elem': ctrl_1_list_reversed_elem, 'flow_list_reversed_other': flow_list_reversed_other, 'ctrl_1_list_reversed_other': ctrl_1_list_reversed_other, 'flow_list_indexof_key': flow_list_indexof_key, 'ctrl_1_list_indexof_key': ctrl_1_list_indexof_key, 'flow_list_contains_elem': flow_list_contains_elem, 'ctrl_1_list_contains_elem': ctrl_1_list_contains_elem, 'flow_list_from_elem': flow_list_from_elem, 'ctrl_1_list_from_elem': ctrl_1_list_from_elem, 'flow_iterable_first_elem': flow_iterable_first_elem, 'ctrl_1_iterable_first_elem': ctrl_1_iterable_first_elem, 'flow_iterable_last_other': flow_iterable_last_other, 'ctrl_1_iterable_last_other': ctrl_1_iterable_last_other, 'flow_iterable_join_elem': flow_iterable_join_elem, 'ctrl_1_iterable_join_elem': ctrl_1_iterable_join_elem, 'flow_iterable_join_len': flow_iterable_join_len, 'ctrl_1_iterable_join_len': ctrl_1_iterable_join_len, 'flow_iterable_skip_elem': flow_iterable_skip_elem, 'ctrl_1_iterable_skip_elem': ctrl_1_iterable_skip_elem, 'flow_iterable_take_other': flow_iterable_take_other, 'ctrl_1_iterable_take_other': ctrl_1_iterable_take_other, 'flow_iterable_followedby_elem': flow_iterable_followedby_elem, 'ctrl_1_iterable_followedby_elem': ctrl_1_iterable_followedby_elem, 'flow_iterable_toset_elem': flow_iterable_toset_elem, 'ctrl_1_iterable_toset_elem': ctrl_1_iterable_toset_elem, 'flow_set_add_elem': flow_set_add_elem, 'ctrl_1_set_add_elem': ctrl_1_set_add_elem, 'flow_set_contains_elem': flow_set_contains_elem, 'ctrl_1_set_contains_elem': ctrl_1_set_contains_elem, 'flow_set_union_elem': flow_set_union_elem, 'ctrl_1_set_union_elem': ctrl_1_set_union_elem};
