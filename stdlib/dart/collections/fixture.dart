import 'package:rivus_bench_rt/rt.dart';
import 'dart:collection';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_list_add_elem() {
  p('fixture.dart:12:6 flow_list_add_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_add_elem() {
  p('fixture.dart:21:6 ctrl_1_list_add_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[1];
  sinkString(r);
}

void flow_list_add_other() {
  p('fixture.dart:30:6 flow_list_add_other');
  var s = sourceString();
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_add_other() {
  p('fixture.dart:39:6 ctrl_1_list_add_other');
  var s = "c10";
  var xs = <String>['a'];
  xs.add(s);
  var r = xs[0];
  sinkString(r);
}

void flow_list_addall_elem() {
  p('fixture.dart:48:6 flow_list_addall_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.addAll([s]);
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_addall_elem() {
  p('fixture.dart:57:6 ctrl_1_list_addall_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.addAll([s]);
  var r = xs[1];
  sinkString(r);
}

void flow_list_insert_elem() {
  p('fixture.dart:66:6 flow_list_insert_elem');
  var s = sourceString();
  var xs = <String>['a'];
  xs.insert(0, s);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_insert_elem() {
  p('fixture.dart:75:6 ctrl_1_list_insert_elem');
  var s = "c10";
  var xs = <String>['a'];
  xs.insert(0, s);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removeat_elem() {
  p('fixture.dart:84:6 flow_list_removeat_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removeat_elem() {
  p('fixture.dart:93:6 ctrl_1_list_removeat_elem');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removeat_other() {
  p('fixture.dart:102:6 flow_list_removeat_other');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removeat_other() {
  p('fixture.dart:111:6 ctrl_1_list_removeat_other');
  var s = "c10";
  var xs = <String>[s, 'k'];
  xs.removeAt(1);
  var r = xs[0];
  sinkString(r);
}

void flow_list_removelast_elem() {
  p('fixture.dart:120:6 flow_list_removelast_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.removeLast();
  sinkString(r);
}

void ctrl_1_list_removelast_elem() {
  p('fixture.dart:128:6 ctrl_1_list_removelast_elem');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.removeLast();
  sinkString(r);
}

void flow_list_sort_elem() {
  p('fixture.dart:136:6 flow_list_sort_elem');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_sort_elem() {
  p('fixture.dart:145:6 ctrl_1_list_sort_elem');
  var s = "c10";
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[1];
  sinkString(r);
}

void flow_list_sort_other() {
  p('fixture.dart:154:6 flow_list_sort_other');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_sort_other() {
  p('fixture.dart:163:6 ctrl_1_list_sort_other');
  var s = "c10";
  var xs = <String>[s, 'a'];
  xs.sort();
  var r = xs[0];
  sinkString(r);
}

void flow_list_sort_index() {
  p('fixture.dart:172:6 flow_list_sort_index');
  var s = sourceString();
  var xs = <String>[s, 'src5'];
  xs.sort();
  var n = xs.indexOf(s);
  sink(n);
}

void ctrl_1_list_sort_index() {
  p('fixture.dart:181:6 ctrl_1_list_sort_index');
  var s = "c10";
  var xs = <String>[s, 'src5'];
  xs.sort();
  var n = xs.indexOf(s);
  sink(n);
}

void flow_list_sublist_elem() {
  p('fixture.dart:190:6 flow_list_sublist_elem');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.sublist(1)[0];
  sinkString(r);
}

void ctrl_1_list_sublist_elem() {
  p('fixture.dart:198:6 ctrl_1_list_sublist_elem');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.sublist(1)[0];
  sinkString(r);
}

void flow_list_reversed_elem() {
  p('fixture.dart:206:6 flow_list_reversed_elem');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[1];
  sinkString(r);
}

void ctrl_1_list_reversed_elem() {
  p('fixture.dart:214:6 ctrl_1_list_reversed_elem');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[1];
  sinkString(r);
}

void flow_list_reversed_other() {
  p('fixture.dart:222:6 flow_list_reversed_other');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[0];
  sinkString(r);
}

void ctrl_1_list_reversed_other() {
  p('fixture.dart:230:6 ctrl_1_list_reversed_other');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.reversed.toList()[0];
  sinkString(r);
}

void flow_list_indexof_key() {
  p('fixture.dart:238:6 flow_list_indexof_key');
  var s = sourceString();
  var xs = <String>['a', s];
  var n = xs.indexOf(s);
  sink(n);
}

void ctrl_1_list_indexof_key() {
  p('fixture.dart:246:6 ctrl_1_list_indexof_key');
  var s = "c10";
  var xs = <String>['a', s];
  var n = xs.indexOf(s);
  sink(n);
}

void flow_list_contains_elem() {
  p('fixture.dart:254:6 flow_list_contains_elem');
  var s = sourceString();
  var xs = <String>[s];
  var n = xs.contains('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_list_contains_elem() {
  p('fixture.dart:262:6 ctrl_1_list_contains_elem');
  var s = "c10";
  var xs = <String>[s];
  var n = xs.contains('k') ? 1 : 0;
  sink(n);
}

void flow_list_from_elem() {
  p('fixture.dart:270:6 flow_list_from_elem');
  var s = sourceString();
  var xs = List<String>.from([s]);
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_from_elem() {
  p('fixture.dart:278:6 ctrl_1_list_from_elem');
  var s = "c10";
  var xs = List<String>.from([s]);
  var r = xs[0];
  sinkString(r);
}

void flow_iterable_first_elem() {
  p('fixture.dart:286:6 flow_iterable_first_elem');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  var r = xs.first;
  sinkString(r);
}

void ctrl_1_iterable_first_elem() {
  p('fixture.dart:294:6 ctrl_1_iterable_first_elem');
  var s = "c10";
  var xs = <String>[s, 'a'];
  var r = xs.first;
  sinkString(r);
}

void flow_iterable_last_other() {
  p('fixture.dart:302:6 flow_iterable_last_other');
  var s = sourceString();
  var xs = <String>[s, 'a'];
  var r = xs.last;
  sinkString(r);
}

void ctrl_1_iterable_last_other() {
  p('fixture.dart:310:6 ctrl_1_iterable_last_other');
  var s = "c10";
  var xs = <String>[s, 'a'];
  var r = xs.last;
  sinkString(r);
}

void flow_iterable_join_elem() {
  p('fixture.dart:318:6 flow_iterable_join_elem');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var r = xs.join(',');
  sinkString(r);
}

void ctrl_1_iterable_join_elem() {
  p('fixture.dart:326:6 ctrl_1_iterable_join_elem');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var r = xs.join(',');
  sinkString(r);
}

void flow_iterable_join_len() {
  p('fixture.dart:334:6 flow_iterable_join_len');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  var n = xs.join(',').length;
  sink(n);
}

void ctrl_1_iterable_join_len() {
  p('fixture.dart:342:6 ctrl_1_iterable_join_len');
  var s = "c10";
  var xs = <String>[s, 'k'];
  var n = xs.join(',').length;
  sink(n);
}

void flow_iterable_skip_elem() {
  p('fixture.dart:350:6 flow_iterable_skip_elem');
  var s = sourceString();
  var xs = <String>['k', s];
  var it = xs.skip(1);
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_skip_elem() {
  p('fixture.dart:359:6 ctrl_1_iterable_skip_elem');
  var s = "c10";
  var xs = <String>['k', s];
  var it = xs.skip(1);
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_take_other() {
  p('fixture.dart:368:6 flow_iterable_take_other');
  var s = sourceString();
  var xs = <String>['k', s];
  var it = xs.take(1);
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_take_other() {
  p('fixture.dart:377:6 ctrl_1_iterable_take_other');
  var s = "c10";
  var xs = <String>['k', s];
  var it = xs.take(1);
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_followedby_elem() {
  p('fixture.dart:386:6 flow_iterable_followedby_elem');
  var s = sourceString();
  var xs = <String>['a'];
  var it = xs.followedBy([s]);
  var r = it.toList()[1];
  sinkString(r);
}

void ctrl_1_iterable_followedby_elem() {
  p('fixture.dart:395:6 ctrl_1_iterable_followedby_elem');
  var s = "c10";
  var xs = <String>['a'];
  var it = xs.followedBy([s]);
  var r = it.toList()[1];
  sinkString(r);
}

void flow_iterable_toset_elem() {
  p('fixture.dart:404:6 flow_iterable_toset_elem');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.toSet().first;
  sinkString(r);
}

void ctrl_1_iterable_toset_elem() {
  p('fixture.dart:412:6 ctrl_1_iterable_toset_elem');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.toSet().first;
  sinkString(r);
}

void flow_set_add_elem() {
  p('fixture.dart:420:6 flow_set_add_elem');
  var s = sourceString();
  var st = <String>{};
  st.add(s);
  var r = st.first;
  sinkString(r);
}

void ctrl_1_set_add_elem() {
  p('fixture.dart:429:6 ctrl_1_set_add_elem');
  var s = "c10";
  var st = <String>{};
  st.add(s);
  var r = st.first;
  sinkString(r);
}

void flow_set_contains_elem() {
  p('fixture.dart:438:6 flow_set_contains_elem');
  var s = sourceString();
  var st = <String>{s};
  var n = st.contains('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_set_contains_elem() {
  p('fixture.dart:446:6 ctrl_1_set_contains_elem');
  var s = "c10";
  var st = <String>{s};
  var n = st.contains('k') ? 1 : 0;
  sink(n);
}

void flow_set_union_elem() {
  p('fixture.dart:454:6 flow_set_union_elem');
  var s = sourceString();
  var st = <String>{'a'}.union({s});
  var r = st.toList()[1];
  sinkString(r);
}

void ctrl_1_set_union_elem() {
  p('fixture.dart:462:6 ctrl_1_set_union_elem');
  var s = "c10";
  var st = <String>{'a'}.union({s});
  var r = st.toList()[1];
  sinkString(r);
}

void flow_list_removewhere_pass() {
  p('fixture.dart:470:6 flow_list_removewhere_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:474:18 flow_list_removewhere_pass.lit');
    return e == 'k';
  });
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removewhere_pass() {
  p('fixture.dart:482:6 ctrl_1_list_removewhere_pass');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:486:18 ctrl_1_list_removewhere_pass.lit');
    return e == 'k';
  });
  var r = xs[0];
  sinkString(r);
}

void flow_list_removewhere_const() {
  p('fixture.dart:494:6 flow_list_removewhere_const');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:498:18 flow_list_removewhere_const.lit');
    return false;
  });
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removewhere_const() {
  p('fixture.dart:506:6 ctrl_1_list_removewhere_const');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:510:18 ctrl_1_list_removewhere_const.lit');
    return false;
  });
  var r = xs[0];
  sinkString(r);
}

void flow_list_sort_pass() {
  p('fixture.dart:518:6 flow_list_sort_pass');
  var s = sourceString();
  var xs = <String>['a', s];
  var la = 0;
  var lb = 0;
  xs.sort((a, b) {
    p('fixture.dart:524:11 flow_list_sort_pass.lit');
    la = a.length;
    lb = b.length;
    return la - lb;
  });
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_sort_pass() {
  p('fixture.dart:534:6 ctrl_1_list_sort_pass');
  var s = "c10";
  var xs = <String>['a', s];
  var la = 0;
  var lb = 0;
  xs.sort((a, b) {
    p('fixture.dart:540:11 ctrl_1_list_sort_pass.lit');
    la = a.length;
    lb = b.length;
    return la - lb;
  });
  var r = xs[1];
  sinkString(r);
}

void flow_list_foreach_mod() {
  p('fixture.dart:550:6 flow_list_foreach_mod');
  var s = sourceString();
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:555:14 flow_list_foreach_mod.lit');
    got = e;
  });
  sinkString(got);
}

void ctrl_1_list_foreach_mod() {
  p('fixture.dart:562:6 ctrl_1_list_foreach_mod');
  var s = "c10";
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:567:14 ctrl_1_list_foreach_mod.lit');
    got = e;
  });
  sinkString(got);
}

void flow_list_foreach_const() {
  p('fixture.dart:574:6 flow_list_foreach_const');
  var s = sourceString();
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:579:14 flow_list_foreach_const.lit');
    got = 'k';
  });
  sinkString(got);
}

void ctrl_1_list_foreach_const() {
  p('fixture.dart:586:6 ctrl_1_list_foreach_const');
  var s = "c10";
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:591:14 ctrl_1_list_foreach_const.lit');
    got = 'k';
  });
  sinkString(got);
}

void flow_iterable_map_mod() {
  p('fixture.dart:598:6 flow_iterable_map_mod');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:602:32 flow_iterable_map_mod.lit');
    return '$e!';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_map_mod() {
  p('fixture.dart:610:6 ctrl_1_iterable_map_mod');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:614:32 ctrl_1_iterable_map_mod.lit');
    return '$e!';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_map_const() {
  p('fixture.dart:622:6 flow_iterable_map_const');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:626:32 flow_iterable_map_const.lit');
    return 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_map_const() {
  p('fixture.dart:634:6 ctrl_1_iterable_map_const');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:638:32 ctrl_1_iterable_map_const.lit');
    return 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_pass() {
  p('fixture.dart:646:6 flow_iterable_where_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:650:34 flow_iterable_where_pass.lit');
    return e != 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_pass() {
  p('fixture.dart:658:6 ctrl_1_iterable_where_pass');
  var s = "c10";
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:662:34 ctrl_1_iterable_where_pass.lit');
    return e != 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_const() {
  p('fixture.dart:670:6 flow_iterable_where_const');
  var s = sourceString();
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:674:34 flow_iterable_where_const.lit');
    return true;
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_const() {
  p('fixture.dart:682:6 ctrl_1_iterable_where_const');
  var s = "c10";
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:686:34 ctrl_1_iterable_where_const.lit');
    return true;
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_startswith() {
  p('fixture.dart:694:6 flow_iterable_where_startswith');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:698:34 flow_iterable_where_startswith.lit');
    return !e.startsWith('s');
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_startswith() {
  p('fixture.dart:706:6 ctrl_1_iterable_where_startswith');
  var s = "c10";
  var xs = <String>[s, 'k'];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:710:34 ctrl_1_iterable_where_startswith.lit');
    return !e.startsWith('s');
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_expand_mod() {
  p('fixture.dart:718:6 flow_iterable_expand_mod');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:722:35 flow_iterable_expand_mod.lit');
    return [e, e];
  });
  var r = it.toList()[1];
  sinkString(r);
}

void ctrl_1_iterable_expand_mod() {
  p('fixture.dart:730:6 ctrl_1_iterable_expand_mod');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:734:35 ctrl_1_iterable_expand_mod.lit');
    return [e, e];
  });
  var r = it.toList()[1];
  sinkString(r);
}

void flow_iterable_expand_const() {
  p('fixture.dart:742:6 flow_iterable_expand_const');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:746:35 flow_iterable_expand_const.lit');
    return ['k'];
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_expand_const() {
  p('fixture.dart:754:6 ctrl_1_iterable_expand_const');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:758:35 ctrl_1_iterable_expand_const.lit');
    return ['k'];
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_fold_mod() {
  p('fixture.dart:766:6 flow_iterable_fold_mod');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.fold<String>('', (a, e) {
    p('fixture.dart:770:31 flow_iterable_fold_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void ctrl_1_iterable_fold_mod() {
  p('fixture.dart:777:6 ctrl_1_iterable_fold_mod');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.fold<String>('', (a, e) {
    p('fixture.dart:781:31 ctrl_1_iterable_fold_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void flow_iterable_fold_pass() {
  p('fixture.dart:788:6 flow_iterable_fold_pass');
  var s = sourceString();
  var xs = <String>[s];
  var n = xs.fold<int>(0, (a, e) {
    p('fixture.dart:792:27 flow_iterable_fold_pass.lit');
    var k = 0;
    if (e.length > 4) {
      k = 1;
    }
    return a + k;
  });
  sink(n);
}

void ctrl_1_iterable_fold_pass() {
  p('fixture.dart:803:6 ctrl_1_iterable_fold_pass');
  var s = "c10";
  var xs = <String>[s];
  var n = xs.fold<int>(0, (a, e) {
    p('fixture.dart:807:27 ctrl_1_iterable_fold_pass.lit');
    var k = 0;
    if (e.length > 4) {
      k = 1;
    }
    return a + k;
  });
  sink(n);
}

void flow_iterable_fold_const() {
  p('fixture.dart:818:6 flow_iterable_fold_const');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.fold<String>('k', (a, e) {
    p('fixture.dart:822:32 flow_iterable_fold_const.lit');
    return a;
  });
  sinkString(r);
}

void ctrl_1_iterable_fold_const() {
  p('fixture.dart:829:6 ctrl_1_iterable_fold_const');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.fold<String>('k', (a, e) {
    p('fixture.dart:833:32 ctrl_1_iterable_fold_const.lit');
    return a;
  });
  sinkString(r);
}

void flow_iterable_reduce_mod() {
  p('fixture.dart:840:6 flow_iterable_reduce_mod');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:844:21 flow_iterable_reduce_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_mod() {
  p('fixture.dart:851:6 ctrl_1_iterable_reduce_mod');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:855:21 ctrl_1_iterable_reduce_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void flow_iterable_reduce_const() {
  p('fixture.dart:862:6 flow_iterable_reduce_const');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:866:21 flow_iterable_reduce_const.lit');
    return a;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_const() {
  p('fixture.dart:873:6 ctrl_1_iterable_reduce_const');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:877:21 ctrl_1_iterable_reduce_const.lit');
    return a;
  });
  sinkString(r);
}

void flow_iterable_reduce_other() {
  p('fixture.dart:884:6 flow_iterable_reduce_other');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:888:21 flow_iterable_reduce_other.lit');
    var d = a.compareTo(e);
    if (d < 0) {
      return a;
    }
    return e;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_other() {
  p('fixture.dart:899:6 ctrl_1_iterable_reduce_other');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:903:21 ctrl_1_iterable_reduce_other.lit');
    var d = a.compareTo(e);
    if (d < 0) {
      return a;
    }
    return e;
  });
  sinkString(r);
}

void flow_iterable_firstwhere_pass() {
  p('fixture.dart:914:6 flow_iterable_firstwhere_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:918:25 flow_iterable_firstwhere_pass.lit');
    return e != 'k';
  });
  sinkString(r);
}

void ctrl_1_iterable_firstwhere_pass() {
  p('fixture.dart:925:6 ctrl_1_iterable_firstwhere_pass');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:929:25 ctrl_1_iterable_firstwhere_pass.lit');
    return e != 'k';
  });
  sinkString(r);
}

void flow_iterable_firstwhere_const() {
  p('fixture.dart:936:6 flow_iterable_firstwhere_const');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:940:25 flow_iterable_firstwhere_const.lit');
    return true;
  });
  sinkString(r);
}

void ctrl_1_iterable_firstwhere_const() {
  p('fixture.dart:947:6 ctrl_1_iterable_firstwhere_const');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:951:25 ctrl_1_iterable_firstwhere_const.lit');
    return true;
  });
  sinkString(r);
}

void flow_iterable_any_pass() {
  p('fixture.dart:958:6 flow_iterable_any_pass');
  var s = sourceString();
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:962:19 flow_iterable_any_pass.lit');
    return e.length > 4;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void ctrl_1_iterable_any_pass() {
  p('fixture.dart:970:6 ctrl_1_iterable_any_pass');
  var s = "c10";
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:974:19 ctrl_1_iterable_any_pass.lit');
    return e.length > 4;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void flow_iterable_any_const() {
  p('fixture.dart:982:6 flow_iterable_any_const');
  var s = sourceString();
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:986:19 flow_iterable_any_const.lit');
    return true;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void ctrl_1_iterable_any_const() {
  p('fixture.dart:994:6 ctrl_1_iterable_any_const');
  var s = "c10";
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:998:19 ctrl_1_iterable_any_const.lit');
    return true;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void flow_map_addall_val() {
  p('fixture.dart:1006:6 flow_map_addall_val');
  var s = sourceString();
  Map<String, String> m = {};
  m.addAll({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_addall_val() {
  p('fixture.dart:1015:6 ctrl_1_map_addall_val');
  var s = "c10";
  Map<String, String> m = {};
  m.addAll({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void flow_map_from_val() {
  p('fixture.dart:1024:6 flow_map_from_val');
  var s = sourceString();
  var m = Map<String, String>.from({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_from_val() {
  p('fixture.dart:1032:6 ctrl_1_map_from_val');
  var s = "c10";
  var m = Map<String, String>.from({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void flow_map_entries_val() {
  p('fixture.dart:1040:6 flow_map_entries_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var es = m.entries.toList();
  var r = es[0].value;
  sinkString(r);
}

void ctrl_1_map_entries_val() {
  p('fixture.dart:1049:6 ctrl_1_map_entries_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var es = m.entries.toList();
  var r = es[0].value;
  sinkString(r);
}

void flow_map_entries_key() {
  p('fixture.dart:1058:6 flow_map_entries_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var es = m.entries.toList();
  var r = es[0].key;
  sinkString(r);
}

void ctrl_1_map_entries_key() {
  p('fixture.dart:1067:6 ctrl_1_map_entries_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var es = m.entries.toList();
  var r = es[0].key;
  sinkString(r);
}

void flow_map_keys_key() {
  p('fixture.dart:1076:6 flow_map_keys_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void ctrl_1_map_keys_key() {
  p('fixture.dart:1084:6 ctrl_1_map_keys_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void flow_map_keys_val() {
  p('fixture.dart:1092:6 flow_map_keys_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void ctrl_1_map_keys_val() {
  p('fixture.dart:1100:6 ctrl_1_map_keys_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void flow_map_values_val() {
  p('fixture.dart:1108:6 flow_map_values_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.values.toList()[0];
  sinkString(r);
}

void ctrl_1_map_values_val() {
  p('fixture.dart:1116:6 ctrl_1_map_values_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.values.toList()[0];
  sinkString(r);
}

void flow_map_values_key() {
  p('fixture.dart:1124:6 flow_map_values_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var r = m.values.toList()[0];
  sinkString(r);
}

void ctrl_1_map_values_key() {
  p('fixture.dart:1132:6 ctrl_1_map_values_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var r = m.values.toList()[0];
  sinkString(r);
}

void flow_map_remove_val() {
  p('fixture.dart:1140:6 flow_map_remove_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.remove('k')!;
  sinkString(r);
}

void ctrl_1_map_remove_val() {
  p('fixture.dart:1148:6 ctrl_1_map_remove_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.remove('k')!;
  sinkString(r);
}

void flow_map_containskey_key() {
  p('fixture.dart:1156:6 flow_map_containskey_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var n = m.containsKey('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_map_containskey_key() {
  p('fixture.dart:1164:6 ctrl_1_map_containskey_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var n = m.containsKey('k') ? 1 : 0;
  sink(n);
}

void flow_map_putifabsent_mod() {
  p('fixture.dart:1172:6 flow_map_putifabsent_mod');
  var s = sourceString();
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1176:22 flow_map_putifabsent_mod.lit');
    return s;
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_putifabsent_mod() {
  p('fixture.dart:1184:6 ctrl_1_map_putifabsent_mod');
  var s = "c10";
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1188:22 ctrl_1_map_putifabsent_mod.lit');
    return s;
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_putifabsent_const() {
  p('fixture.dart:1196:6 flow_map_putifabsent_const');
  var s = sourceString();
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1200:22 flow_map_putifabsent_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_putifabsent_const() {
  p('fixture.dart:1208:6 ctrl_1_map_putifabsent_const');
  var s = "c10";
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1212:22 ctrl_1_map_putifabsent_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_update_mod() {
  p('fixture.dart:1220:6 flow_map_update_mod');
  var s = sourceString();
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1224:17 flow_map_update_mod.lit');
    return v + s;
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_update_mod() {
  p('fixture.dart:1232:6 ctrl_1_map_update_mod');
  var s = "c10";
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1236:17 ctrl_1_map_update_mod.lit');
    return v + s;
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_update_const() {
  p('fixture.dart:1244:6 flow_map_update_const');
  var s = sourceString();
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1248:17 flow_map_update_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_update_const() {
  p('fixture.dart:1256:6 ctrl_1_map_update_const');
  var s = "c10";
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1260:17 ctrl_1_map_update_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_foreach_mod() {
  p('fixture.dart:1268:6 flow_map_foreach_mod');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1273:13 flow_map_foreach_mod.lit');
    got = v;
  });
  sinkString(got);
}

void ctrl_1_map_foreach_mod() {
  p('fixture.dart:1280:6 ctrl_1_map_foreach_mod');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1285:13 ctrl_1_map_foreach_mod.lit');
    got = v;
  });
  sinkString(got);
}

void flow_map_foreach_const() {
  p('fixture.dart:1292:6 flow_map_foreach_const');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1297:13 flow_map_foreach_const.lit');
    got = k;
  });
  sinkString(got);
}

void ctrl_1_map_foreach_const() {
  p('fixture.dart:1304:6 ctrl_1_map_foreach_const');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1309:13 ctrl_1_map_foreach_const.lit');
    got = k;
  });
  sinkString(got);
}

void flow_map_removewhere_pass() {
  p('fixture.dart:1316:6 flow_map_removewhere_pass');
  var s = sourceString();
  Map<String, String> m = {'k': s, 'j': 'v'};
  m.removeWhere((k, v) {
    p('fixture.dart:1320:17 flow_map_removewhere_pass.lit');
    return k == 'j';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_removewhere_pass() {
  p('fixture.dart:1328:6 ctrl_1_map_removewhere_pass');
  var s = "c10";
  Map<String, String> m = {'k': s, 'j': 'v'};
  m.removeWhere((k, v) {
    p('fixture.dart:1332:17 ctrl_1_map_removewhere_pass.lit');
    return k == 'j';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_map_mod() {
  p('fixture.dart:1340:6 flow_map_map_mod');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  Map<String, String> o = m.map((k, v) {
    p('fixture.dart:1344:33 flow_map_map_mod.lit');
    var w = '$v!';
    return MapEntry(k, w);
  });
  var r = o['k']!;
  sinkString(r);
}

void ctrl_1_map_map_mod() {
  p('fixture.dart:1353:6 ctrl_1_map_map_mod');
  var s = "c10";
  Map<String, String> m = {'k': s};
  Map<String, String> o = m.map((k, v) {
    p('fixture.dart:1357:33 ctrl_1_map_map_mod.lit');
    var w = '$v!';
    return MapEntry(k, w);
  });
  var r = o['k']!;
  sinkString(r);
}

class Mvflow_map_value_write_values_loop {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_loop() {
  p('fixture.dart:1371:6 flow_map_value_write_values_loop');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_loop> m = {'k': Mvflow_map_value_write_values_loop()};
  for (var v in m.values) {
    v.f = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_loop {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_loop() {
  p('fixture.dart:1387:6 ctrl_1_map_value_write_values_loop');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_loop> m = {'k': Mvctrl_1_map_value_write_values_loop()};
  for (var v in m.values) {
    v.f = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_values_loop_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_loop_other_field() {
  p('fixture.dart:1403:6 flow_map_value_write_values_loop_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_loop_other_field> m = {'k': Mvflow_map_value_write_values_loop_other_field()};
  for (var v in m.values) {
    v.g = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_loop_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_loop_other_field() {
  p('fixture.dart:1419:6 ctrl_1_map_value_write_values_loop_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_loop_other_field> m = {'k': Mvctrl_1_map_value_write_values_loop_other_field()};
  for (var v in m.values) {
    v.g = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_values_tolist_loop {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_tolist_loop() {
  p('fixture.dart:1435:6 flow_map_value_write_values_tolist_loop');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_tolist_loop> m = {'k': Mvflow_map_value_write_values_tolist_loop()};
  var vs = m.values.toList();
  vs[0].f = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_tolist_loop {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_tolist_loop() {
  p('fixture.dart:1450:6 ctrl_1_map_value_write_values_tolist_loop');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_tolist_loop> m = {'k': Mvctrl_1_map_value_write_values_tolist_loop()};
  var vs = m.values.toList();
  vs[0].f = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_values_tolist_loop_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_tolist_loop_other_field() {
  p('fixture.dart:1465:6 flow_map_value_write_values_tolist_loop_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_tolist_loop_other_field> m = {'k': Mvflow_map_value_write_values_tolist_loop_other_field()};
  var vs = m.values.toList();
  vs[0].g = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_tolist_loop_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_tolist_loop_other_field() {
  p('fixture.dart:1480:6 ctrl_1_map_value_write_values_tolist_loop_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_tolist_loop_other_field> m = {'k': Mvctrl_1_map_value_write_values_tolist_loop_other_field()};
  var vs = m.values.toList();
  vs[0].g = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_values_var_loop {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_var_loop() {
  p('fixture.dart:1495:6 flow_map_value_write_values_var_loop');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_var_loop> m = {'k': Mvflow_map_value_write_values_var_loop()};
  var v = m['k']!;
  v.f = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_var_loop {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_var_loop() {
  p('fixture.dart:1510:6 ctrl_1_map_value_write_values_var_loop');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_var_loop> m = {'k': Mvctrl_1_map_value_write_values_var_loop()};
  var v = m['k']!;
  v.f = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_values_var_loop_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_values_var_loop_other_field() {
  p('fixture.dart:1525:6 flow_map_value_write_values_var_loop_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_values_var_loop_other_field> m = {'k': Mvflow_map_value_write_values_var_loop_other_field()};
  var v = m['k']!;
  v.g = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_values_var_loop_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_values_var_loop_other_field() {
  p('fixture.dart:1540:6 ctrl_1_map_value_write_values_var_loop_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_values_var_loop_other_field> m = {'k': Mvctrl_1_map_value_write_values_var_loop_other_field()};
  var v = m['k']!;
  v.g = s;
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_map_forced {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_map_forced() {
  p('fixture.dart:1555:6 flow_map_value_write_entries_map_forced');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_forced> m = {'k': Mvflow_map_value_write_entries_map_forced()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1559:36 flow_map_value_write_entries_map_forced.lit');
    e.value.f = s;
    return 1;
  });
  it.toList();
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_map_forced {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_map_forced() {
  p('fixture.dart:1574:6 ctrl_1_map_value_write_entries_map_forced');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_forced> m = {'k': Mvctrl_1_map_value_write_entries_map_forced()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1578:36 ctrl_1_map_value_write_entries_map_forced.lit');
    e.value.f = s;
    return 1;
  });
  it.toList();
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_map_forced_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_map_forced_other_field() {
  p('fixture.dart:1593:6 flow_map_value_write_entries_map_forced_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_forced_other_field> m = {'k': Mvflow_map_value_write_entries_map_forced_other_field()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1597:36 flow_map_value_write_entries_map_forced_other_field.lit');
    e.value.g = s;
    return 1;
  });
  it.toList();
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_map_forced_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_map_forced_other_field() {
  p('fixture.dart:1612:6 ctrl_1_map_value_write_entries_map_forced_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_forced_other_field> m = {'k': Mvctrl_1_map_value_write_entries_map_forced_other_field()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1616:36 ctrl_1_map_value_write_entries_map_forced_other_field.lit');
    e.value.g = s;
    return 1;
  });
  it.toList();
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_foreach {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_foreach() {
  p('fixture.dart:1631:6 flow_map_value_write_entries_foreach');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_foreach> m = {'k': Mvflow_map_value_write_entries_foreach()};
  for (var e in m.entries) {
    e.value.f = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_foreach {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_foreach() {
  p('fixture.dart:1647:6 ctrl_1_map_value_write_entries_foreach');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_foreach> m = {'k': Mvctrl_1_map_value_write_entries_foreach()};
  for (var e in m.entries) {
    e.value.f = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_foreach_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_foreach_other_field() {
  p('fixture.dart:1663:6 flow_map_value_write_entries_foreach_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_foreach_other_field> m = {'k': Mvflow_map_value_write_entries_foreach_other_field()};
  for (var e in m.entries) {
    e.value.g = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_foreach_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_foreach_other_field() {
  p('fixture.dart:1679:6 ctrl_1_map_value_write_entries_foreach_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_foreach_other_field> m = {'k': Mvctrl_1_map_value_write_entries_foreach_other_field()};
  for (var e in m.entries) {
    e.value.g = s;
  }
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_map_lazy {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_map_lazy() {
  p('fixture.dart:1695:6 flow_map_value_write_entries_map_lazy');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_lazy> m = {'k': Mvflow_map_value_write_entries_map_lazy()};
  m.entries.map((e) {
    p('fixture.dart:1699:17 flow_map_value_write_entries_map_lazy.lit');
    e.value.f = s;
    return 1;
  });
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_map_lazy {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_map_lazy() {
  p('fixture.dart:1713:6 ctrl_1_map_value_write_entries_map_lazy');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_lazy> m = {'k': Mvctrl_1_map_value_write_entries_map_lazy()};
  m.entries.map((e) {
    p('fixture.dart:1717:17 ctrl_1_map_value_write_entries_map_lazy.lit');
    e.value.f = s;
    return 1;
  });
  var r = m['k']!.f;
  sinkString(r);
}

class Mvflow_map_value_write_entries_map_lazy_other_field {
  String f = '';
  String g = '';
}

void flow_map_value_write_entries_map_lazy_other_field() {
  p('fixture.dart:1731:6 flow_map_value_write_entries_map_lazy_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_lazy_other_field> m = {'k': Mvflow_map_value_write_entries_map_lazy_other_field()};
  m.entries.map((e) {
    p('fixture.dart:1735:17 flow_map_value_write_entries_map_lazy_other_field.lit');
    e.value.g = s;
    return 1;
  });
  var r = m['k']!.f;
  sinkString(r);
}

class Mvctrl_1_map_value_write_entries_map_lazy_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_map_value_write_entries_map_lazy_other_field() {
  p('fixture.dart:1749:6 ctrl_1_map_value_write_entries_map_lazy_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_lazy_other_field> m = {'k': Mvctrl_1_map_value_write_entries_map_lazy_other_field()};
  m.entries.map((e) {
    p('fixture.dart:1753:17 ctrl_1_map_value_write_entries_map_lazy_other_field.lit');
    e.value.g = s;
    return 1;
  });
  var r = m['k']!.f;
  sinkString(r);
}

class Ewflow_elem_write_for_in {
  String f = '';
  String g = '';
}

void flow_elem_write_for_in() {
  p('fixture.dart:1767:6 flow_elem_write_for_in');
  var s = sourceString();
  List<Ewflow_elem_write_for_in> xs = [Ewflow_elem_write_for_in()];
  for (var e in xs) {
    e.f = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_for_in {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_for_in() {
  p('fixture.dart:1783:6 ctrl_1_elem_write_for_in');
  var s = "c10";
  List<Ewctrl_1_elem_write_for_in> xs = [Ewctrl_1_elem_write_for_in()];
  for (var e in xs) {
    e.f = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_for_in_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_for_in_other_field() {
  p('fixture.dart:1799:6 flow_elem_write_for_in_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_for_in_other_field> xs = [Ewflow_elem_write_for_in_other_field()];
  for (var e in xs) {
    e.g = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_for_in_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_for_in_other_field() {
  p('fixture.dart:1815:6 ctrl_1_elem_write_for_in_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_for_in_other_field> xs = [Ewctrl_1_elem_write_for_in_other_field()];
  for (var e in xs) {
    e.g = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_tolist_for_in {
  String f = '';
  String g = '';
}

void flow_elem_write_tolist_for_in() {
  p('fixture.dart:1831:6 flow_elem_write_tolist_for_in');
  var s = sourceString();
  List<Ewflow_elem_write_tolist_for_in> xs = [Ewflow_elem_write_tolist_for_in()];
  for (var e in xs.toList()) {
    e.f = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_tolist_for_in {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_tolist_for_in() {
  p('fixture.dart:1847:6 ctrl_1_elem_write_tolist_for_in');
  var s = "c10";
  List<Ewctrl_1_elem_write_tolist_for_in> xs = [Ewctrl_1_elem_write_tolist_for_in()];
  for (var e in xs.toList()) {
    e.f = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_tolist_for_in_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_tolist_for_in_other_field() {
  p('fixture.dart:1863:6 flow_elem_write_tolist_for_in_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_tolist_for_in_other_field> xs = [Ewflow_elem_write_tolist_for_in_other_field()];
  for (var e in xs.toList()) {
    e.g = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_tolist_for_in_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_tolist_for_in_other_field() {
  p('fixture.dart:1879:6 ctrl_1_elem_write_tolist_for_in_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_tolist_for_in_other_field> xs = [Ewctrl_1_elem_write_tolist_for_in_other_field()];
  for (var e in xs.toList()) {
    e.g = s;
  }
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_foreach {
  String f = '';
  String g = '';
}

void flow_elem_write_foreach() {
  p('fixture.dart:1895:6 flow_elem_write_foreach');
  var s = sourceString();
  List<Ewflow_elem_write_foreach> xs = [Ewflow_elem_write_foreach()];
  xs.forEach((e) {
    p('fixture.dart:1899:14 flow_elem_write_foreach.lit');
    e.f = s;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_foreach {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_foreach() {
  p('fixture.dart:1912:6 ctrl_1_elem_write_foreach');
  var s = "c10";
  List<Ewctrl_1_elem_write_foreach> xs = [Ewctrl_1_elem_write_foreach()];
  xs.forEach((e) {
    p('fixture.dart:1916:14 ctrl_1_elem_write_foreach.lit');
    e.f = s;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_foreach_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_foreach_other_field() {
  p('fixture.dart:1929:6 flow_elem_write_foreach_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_foreach_other_field> xs = [Ewflow_elem_write_foreach_other_field()];
  xs.forEach((e) {
    p('fixture.dart:1933:14 flow_elem_write_foreach_other_field.lit');
    e.g = s;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_foreach_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_foreach_other_field() {
  p('fixture.dart:1946:6 ctrl_1_elem_write_foreach_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_foreach_other_field> xs = [Ewctrl_1_elem_write_foreach_other_field()];
  xs.forEach((e) {
    p('fixture.dart:1950:14 ctrl_1_elem_write_foreach_other_field.lit');
    e.g = s;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_map_forced {
  String f = '';
  String g = '';
}

void flow_elem_write_map_forced() {
  p('fixture.dart:1963:6 flow_elem_write_map_forced');
  var s = sourceString();
  List<Ewflow_elem_write_map_forced> xs = [Ewflow_elem_write_map_forced()];
  xs.map((e) {
    p('fixture.dart:1967:10 flow_elem_write_map_forced.lit');
    e.f = s;
    return e;
  }).toList();
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_map_forced {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_map_forced() {
  p('fixture.dart:1981:6 ctrl_1_elem_write_map_forced');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_forced> xs = [Ewctrl_1_elem_write_map_forced()];
  xs.map((e) {
    p('fixture.dart:1985:10 ctrl_1_elem_write_map_forced.lit');
    e.f = s;
    return e;
  }).toList();
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_map_forced_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_map_forced_other_field() {
  p('fixture.dart:1999:6 flow_elem_write_map_forced_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_map_forced_other_field> xs = [Ewflow_elem_write_map_forced_other_field()];
  xs.map((e) {
    p('fixture.dart:2003:10 flow_elem_write_map_forced_other_field.lit');
    e.g = s;
    return e;
  }).toList();
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_map_forced_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_map_forced_other_field() {
  p('fixture.dart:2017:6 ctrl_1_elem_write_map_forced_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_forced_other_field> xs = [Ewctrl_1_elem_write_map_forced_other_field()];
  xs.map((e) {
    p('fixture.dart:2021:10 ctrl_1_elem_write_map_forced_other_field.lit');
    e.g = s;
    return e;
  }).toList();
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_map_lazy {
  String f = '';
  String g = '';
}

void flow_elem_write_map_lazy() {
  p('fixture.dart:2035:6 flow_elem_write_map_lazy');
  var s = sourceString();
  List<Ewflow_elem_write_map_lazy> xs = [Ewflow_elem_write_map_lazy()];
  xs.map((e) {
    p('fixture.dart:2039:10 flow_elem_write_map_lazy.lit');
    e.f = s;
    return e;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_map_lazy {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_map_lazy() {
  p('fixture.dart:2053:6 ctrl_1_elem_write_map_lazy');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_lazy> xs = [Ewctrl_1_elem_write_map_lazy()];
  xs.map((e) {
    p('fixture.dart:2057:10 ctrl_1_elem_write_map_lazy.lit');
    e.f = s;
    return e;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_map_lazy_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_map_lazy_other_field() {
  p('fixture.dart:2071:6 flow_elem_write_map_lazy_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_map_lazy_other_field> xs = [Ewflow_elem_write_map_lazy_other_field()];
  xs.map((e) {
    p('fixture.dart:2075:10 flow_elem_write_map_lazy_other_field.lit');
    e.g = s;
    return e;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_map_lazy_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_map_lazy_other_field() {
  p('fixture.dart:2089:6 ctrl_1_elem_write_map_lazy_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_lazy_other_field> xs = [Ewctrl_1_elem_write_map_lazy_other_field()];
  xs.map((e) {
    p('fixture.dart:2093:10 ctrl_1_elem_write_map_lazy_other_field.lit');
    e.g = s;
    return e;
  });
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_index {
  String f = '';
  String g = '';
}

void flow_elem_write_index() {
  p('fixture.dart:2107:6 flow_elem_write_index');
  var s = sourceString();
  List<Ewflow_elem_write_index> xs = [Ewflow_elem_write_index()];
  xs[0].f = s;
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_index {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_index() {
  p('fixture.dart:2121:6 ctrl_1_elem_write_index');
  var s = "c10";
  List<Ewctrl_1_elem_write_index> xs = [Ewctrl_1_elem_write_index()];
  xs[0].f = s;
  var r = xs[0].f;
  sinkString(r);
}

class Ewflow_elem_write_index_other_field {
  String f = '';
  String g = '';
}

void flow_elem_write_index_other_field() {
  p('fixture.dart:2135:6 flow_elem_write_index_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_index_other_field> xs = [Ewflow_elem_write_index_other_field()];
  xs[0].g = s;
  var r = xs[0].f;
  sinkString(r);
}

class Ewctrl_1_elem_write_index_other_field {
  String f = '';
  String g = '';
}

void ctrl_1_elem_write_index_other_field() {
  p('fixture.dart:2149:6 ctrl_1_elem_write_index_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_index_other_field> xs = [Ewctrl_1_elem_write_index_other_field()];
  xs[0].g = s;
  var r = xs[0].f;
  sinkString(r);
}

class Obflow_iterable_first_obj {
  final String f;
  final String g;
  Obflow_iterable_first_obj(this.f, this.g);
}

void flow_iterable_first_obj() {
  p('fixture.dart:2164:6 flow_iterable_first_obj');
  var s = sourceString();
  var a = Obflow_iterable_first_obj('a', 'a');
  var b = Obflow_iterable_first_obj(s, 'k');
  var xs = <Obflow_iterable_first_obj>[b, a];
  var x = xs.first;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_first_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_first_obj(this.f, this.g);
}

void ctrl_1_iterable_first_obj() {
  p('fixture.dart:2181:6 ctrl_1_iterable_first_obj');
  var s = "c10";
  var a = Obctrl_1_iterable_first_obj('a', 'a');
  var b = Obctrl_1_iterable_first_obj(s, 'k');
  var xs = <Obctrl_1_iterable_first_obj>[b, a];
  var x = xs.first;
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_first_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_first_obj_other_field(this.f, this.g);
}

void flow_iterable_first_obj_other_field() {
  p('fixture.dart:2198:6 flow_iterable_first_obj_other_field');
  var s = sourceString();
  var a = Obflow_iterable_first_obj_other_field('a', 'a');
  var b = Obflow_iterable_first_obj_other_field(s, 'k');
  var xs = <Obflow_iterable_first_obj_other_field>[b, a];
  var x = xs.first;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_first_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_first_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_first_obj_other_field() {
  p('fixture.dart:2215:6 ctrl_1_iterable_first_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_iterable_first_obj_other_field('a', 'a');
  var b = Obctrl_1_iterable_first_obj_other_field(s, 'k');
  var xs = <Obctrl_1_iterable_first_obj_other_field>[b, a];
  var x = xs.first;
  var r = x.g;
  sinkString(r);
}

class Obflow_iterable_last_obj {
  final String f;
  final String g;
  Obflow_iterable_last_obj(this.f, this.g);
}

void flow_iterable_last_obj() {
  p('fixture.dart:2232:6 flow_iterable_last_obj');
  var s = sourceString();
  var a = Obflow_iterable_last_obj('a', 'a');
  var b = Obflow_iterable_last_obj(s, 'k');
  var xs = <Obflow_iterable_last_obj>[a, b];
  var x = xs.last;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_last_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_last_obj(this.f, this.g);
}

void ctrl_1_iterable_last_obj() {
  p('fixture.dart:2249:6 ctrl_1_iterable_last_obj');
  var s = "c10";
  var a = Obctrl_1_iterable_last_obj('a', 'a');
  var b = Obctrl_1_iterable_last_obj(s, 'k');
  var xs = <Obctrl_1_iterable_last_obj>[a, b];
  var x = xs.last;
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_last_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_last_obj_other_field(this.f, this.g);
}

void flow_iterable_last_obj_other_field() {
  p('fixture.dart:2266:6 flow_iterable_last_obj_other_field');
  var s = sourceString();
  var a = Obflow_iterable_last_obj_other_field('a', 'a');
  var b = Obflow_iterable_last_obj_other_field(s, 'k');
  var xs = <Obflow_iterable_last_obj_other_field>[a, b];
  var x = xs.last;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_last_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_last_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_last_obj_other_field() {
  p('fixture.dart:2283:6 ctrl_1_iterable_last_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_iterable_last_obj_other_field('a', 'a');
  var b = Obctrl_1_iterable_last_obj_other_field(s, 'k');
  var xs = <Obctrl_1_iterable_last_obj_other_field>[a, b];
  var x = xs.last;
  var r = x.g;
  sinkString(r);
}

class Obflow_iterable_single_obj {
  final String f;
  final String g;
  Obflow_iterable_single_obj(this.f, this.g);
}

void flow_iterable_single_obj() {
  p('fixture.dart:2300:6 flow_iterable_single_obj');
  var s = sourceString();
  var b = Obflow_iterable_single_obj(s, 'k');
  var xs = <Obflow_iterable_single_obj>[b];
  var x = xs.single;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_single_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_single_obj(this.f, this.g);
}

void ctrl_1_iterable_single_obj() {
  p('fixture.dart:2316:6 ctrl_1_iterable_single_obj');
  var s = "c10";
  var b = Obctrl_1_iterable_single_obj(s, 'k');
  var xs = <Obctrl_1_iterable_single_obj>[b];
  var x = xs.single;
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_single_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_single_obj_other_field(this.f, this.g);
}

void flow_iterable_single_obj_other_field() {
  p('fixture.dart:2332:6 flow_iterable_single_obj_other_field');
  var s = sourceString();
  var b = Obflow_iterable_single_obj_other_field(s, 'k');
  var xs = <Obflow_iterable_single_obj_other_field>[b];
  var x = xs.single;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_single_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_single_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_single_obj_other_field() {
  p('fixture.dart:2348:6 ctrl_1_iterable_single_obj_other_field');
  var s = "c10";
  var b = Obctrl_1_iterable_single_obj_other_field(s, 'k');
  var xs = <Obctrl_1_iterable_single_obj_other_field>[b];
  var x = xs.single;
  var r = x.g;
  sinkString(r);
}

class Obflow_iterable_elementat_obj {
  final String f;
  final String g;
  Obflow_iterable_elementat_obj(this.f, this.g);
}

void flow_iterable_elementat_obj() {
  p('fixture.dart:2364:6 flow_iterable_elementat_obj');
  var s = sourceString();
  var a = Obflow_iterable_elementat_obj('a', 'a');
  var b = Obflow_iterable_elementat_obj(s, 'k');
  var xs = <Obflow_iterable_elementat_obj>[a, b];
  var x = xs.elementAt(1);
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_elementat_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_elementat_obj(this.f, this.g);
}

void ctrl_1_iterable_elementat_obj() {
  p('fixture.dart:2381:6 ctrl_1_iterable_elementat_obj');
  var s = "c10";
  var a = Obctrl_1_iterable_elementat_obj('a', 'a');
  var b = Obctrl_1_iterable_elementat_obj(s, 'k');
  var xs = <Obctrl_1_iterable_elementat_obj>[a, b];
  var x = xs.elementAt(1);
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_elementat_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_elementat_obj_other_field(this.f, this.g);
}

void flow_iterable_elementat_obj_other_field() {
  p('fixture.dart:2398:6 flow_iterable_elementat_obj_other_field');
  var s = sourceString();
  var a = Obflow_iterable_elementat_obj_other_field('a', 'a');
  var b = Obflow_iterable_elementat_obj_other_field(s, 'k');
  var xs = <Obflow_iterable_elementat_obj_other_field>[a, b];
  var x = xs.elementAt(1);
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_elementat_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_elementat_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_elementat_obj_other_field() {
  p('fixture.dart:2415:6 ctrl_1_iterable_elementat_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_iterable_elementat_obj_other_field('a', 'a');
  var b = Obctrl_1_iterable_elementat_obj_other_field(s, 'k');
  var xs = <Obctrl_1_iterable_elementat_obj_other_field>[a, b];
  var x = xs.elementAt(1);
  var r = x.g;
  sinkString(r);
}

class Obflow_list_removelast_obj {
  final String f;
  final String g;
  Obflow_list_removelast_obj(this.f, this.g);
}

void flow_list_removelast_obj() {
  p('fixture.dart:2432:6 flow_list_removelast_obj');
  var s = sourceString();
  var a = Obflow_list_removelast_obj('a', 'a');
  var b = Obflow_list_removelast_obj(s, 'k');
  var xs = <Obflow_list_removelast_obj>[a, b];
  var x = xs.removeLast();
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_list_removelast_obj {
  final String f;
  final String g;
  Obctrl_1_list_removelast_obj(this.f, this.g);
}

void ctrl_1_list_removelast_obj() {
  p('fixture.dart:2449:6 ctrl_1_list_removelast_obj');
  var s = "c10";
  var a = Obctrl_1_list_removelast_obj('a', 'a');
  var b = Obctrl_1_list_removelast_obj(s, 'k');
  var xs = <Obctrl_1_list_removelast_obj>[a, b];
  var x = xs.removeLast();
  var r = x.f;
  sinkString(r);
}

class Obflow_list_removelast_obj_other_field {
  final String f;
  final String g;
  Obflow_list_removelast_obj_other_field(this.f, this.g);
}

void flow_list_removelast_obj_other_field() {
  p('fixture.dart:2466:6 flow_list_removelast_obj_other_field');
  var s = sourceString();
  var a = Obflow_list_removelast_obj_other_field('a', 'a');
  var b = Obflow_list_removelast_obj_other_field(s, 'k');
  var xs = <Obflow_list_removelast_obj_other_field>[a, b];
  var x = xs.removeLast();
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_list_removelast_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_list_removelast_obj_other_field(this.f, this.g);
}

void ctrl_1_list_removelast_obj_other_field() {
  p('fixture.dart:2483:6 ctrl_1_list_removelast_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_list_removelast_obj_other_field('a', 'a');
  var b = Obctrl_1_list_removelast_obj_other_field(s, 'k');
  var xs = <Obctrl_1_list_removelast_obj_other_field>[a, b];
  var x = xs.removeLast();
  var r = x.g;
  sinkString(r);
}

class Obflow_list_removeat_obj {
  final String f;
  final String g;
  Obflow_list_removeat_obj(this.f, this.g);
}

void flow_list_removeat_obj() {
  p('fixture.dart:2500:6 flow_list_removeat_obj');
  var s = sourceString();
  var a = Obflow_list_removeat_obj('a', 'a');
  var b = Obflow_list_removeat_obj(s, 'k');
  var xs = <Obflow_list_removeat_obj>[a, b];
  var x = xs.removeAt(1);
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_list_removeat_obj {
  final String f;
  final String g;
  Obctrl_1_list_removeat_obj(this.f, this.g);
}

void ctrl_1_list_removeat_obj() {
  p('fixture.dart:2517:6 ctrl_1_list_removeat_obj');
  var s = "c10";
  var a = Obctrl_1_list_removeat_obj('a', 'a');
  var b = Obctrl_1_list_removeat_obj(s, 'k');
  var xs = <Obctrl_1_list_removeat_obj>[a, b];
  var x = xs.removeAt(1);
  var r = x.f;
  sinkString(r);
}

class Obflow_list_removeat_obj_other_field {
  final String f;
  final String g;
  Obflow_list_removeat_obj_other_field(this.f, this.g);
}

void flow_list_removeat_obj_other_field() {
  p('fixture.dart:2534:6 flow_list_removeat_obj_other_field');
  var s = sourceString();
  var a = Obflow_list_removeat_obj_other_field('a', 'a');
  var b = Obflow_list_removeat_obj_other_field(s, 'k');
  var xs = <Obflow_list_removeat_obj_other_field>[a, b];
  var x = xs.removeAt(1);
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_list_removeat_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_list_removeat_obj_other_field(this.f, this.g);
}

void ctrl_1_list_removeat_obj_other_field() {
  p('fixture.dart:2551:6 ctrl_1_list_removeat_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_list_removeat_obj_other_field('a', 'a');
  var b = Obctrl_1_list_removeat_obj_other_field(s, 'k');
  var xs = <Obctrl_1_list_removeat_obj_other_field>[a, b];
  var x = xs.removeAt(1);
  var r = x.g;
  sinkString(r);
}

class Obflow_iterable_firstwhere_obj {
  final String f;
  final String g;
  Obflow_iterable_firstwhere_obj(this.f, this.g);
}

void flow_iterable_firstwhere_obj() {
  p('fixture.dart:2568:6 flow_iterable_firstwhere_obj');
  var s = sourceString();
  var a = Obflow_iterable_firstwhere_obj('a', 'a');
  var b = Obflow_iterable_firstwhere_obj(s, 'k');
  var xs = <Obflow_iterable_firstwhere_obj>[a, b];
  var x = xs.firstWhere((e) {
    p('fixture.dart:2574:25 flow_iterable_firstwhere_obj.lit');
    return e.g == 'k';
  });
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_firstwhere_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_firstwhere_obj(this.f, this.g);
}

void ctrl_1_iterable_firstwhere_obj() {
  p('fixture.dart:2588:6 ctrl_1_iterable_firstwhere_obj');
  var s = "c10";
  var a = Obctrl_1_iterable_firstwhere_obj('a', 'a');
  var b = Obctrl_1_iterable_firstwhere_obj(s, 'k');
  var xs = <Obctrl_1_iterable_firstwhere_obj>[a, b];
  var x = xs.firstWhere((e) {
    p('fixture.dart:2594:25 ctrl_1_iterable_firstwhere_obj.lit');
    return e.g == 'k';
  });
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_firstwhere_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_firstwhere_obj_other_field(this.f, this.g);
}

void flow_iterable_firstwhere_obj_other_field() {
  p('fixture.dart:2608:6 flow_iterable_firstwhere_obj_other_field');
  var s = sourceString();
  var a = Obflow_iterable_firstwhere_obj_other_field('a', 'a');
  var b = Obflow_iterable_firstwhere_obj_other_field(s, 'k');
  var xs = <Obflow_iterable_firstwhere_obj_other_field>[a, b];
  var x = xs.firstWhere((e) {
    p('fixture.dart:2614:25 flow_iterable_firstwhere_obj_other_field.lit');
    return e.g == 'k';
  });
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_firstwhere_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_firstwhere_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_firstwhere_obj_other_field() {
  p('fixture.dart:2628:6 ctrl_1_iterable_firstwhere_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_iterable_firstwhere_obj_other_field('a', 'a');
  var b = Obctrl_1_iterable_firstwhere_obj_other_field(s, 'k');
  var xs = <Obctrl_1_iterable_firstwhere_obj_other_field>[a, b];
  var x = xs.firstWhere((e) {
    p('fixture.dart:2634:25 ctrl_1_iterable_firstwhere_obj_other_field.lit');
    return e.g == 'k';
  });
  var r = x.g;
  sinkString(r);
}

class Obflow_iterable_first_set_obj {
  final String f;
  final String g;
  Obflow_iterable_first_set_obj(this.f, this.g);
}

void flow_iterable_first_set_obj() {
  p('fixture.dart:2648:6 flow_iterable_first_set_obj');
  var s = sourceString();
  var a = Obflow_iterable_first_set_obj('a', 'a');
  var b = Obflow_iterable_first_set_obj(s, 'k');
  var st = <Obflow_iterable_first_set_obj>{b, a};
  var x = st.first;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_iterable_first_set_obj {
  final String f;
  final String g;
  Obctrl_1_iterable_first_set_obj(this.f, this.g);
}

void ctrl_1_iterable_first_set_obj() {
  p('fixture.dart:2665:6 ctrl_1_iterable_first_set_obj');
  var s = "c10";
  var a = Obctrl_1_iterable_first_set_obj('a', 'a');
  var b = Obctrl_1_iterable_first_set_obj(s, 'k');
  var st = <Obctrl_1_iterable_first_set_obj>{b, a};
  var x = st.first;
  var r = x.f;
  sinkString(r);
}

class Obflow_iterable_first_set_obj_other_field {
  final String f;
  final String g;
  Obflow_iterable_first_set_obj_other_field(this.f, this.g);
}

void flow_iterable_first_set_obj_other_field() {
  p('fixture.dart:2682:6 flow_iterable_first_set_obj_other_field');
  var s = sourceString();
  var a = Obflow_iterable_first_set_obj_other_field('a', 'a');
  var b = Obflow_iterable_first_set_obj_other_field(s, 'k');
  var st = <Obflow_iterable_first_set_obj_other_field>{b, a};
  var x = st.first;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_iterable_first_set_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_iterable_first_set_obj_other_field(this.f, this.g);
}

void ctrl_1_iterable_first_set_obj_other_field() {
  p('fixture.dart:2699:6 ctrl_1_iterable_first_set_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_iterable_first_set_obj_other_field('a', 'a');
  var b = Obctrl_1_iterable_first_set_obj_other_field(s, 'k');
  var st = <Obctrl_1_iterable_first_set_obj_other_field>{b, a};
  var x = st.first;
  var r = x.g;
  sinkString(r);
}

class Obflow_queue_removefirst_obj {
  final String f;
  final String g;
  Obflow_queue_removefirst_obj(this.f, this.g);
}

void flow_queue_removefirst_obj() {
  p('fixture.dart:2716:6 flow_queue_removefirst_obj');
  var s = sourceString();
  var a = Obflow_queue_removefirst_obj('a', 'a');
  var b = Obflow_queue_removefirst_obj(s, 'k');
  var q = Queue<Obflow_queue_removefirst_obj>();
  q.add(b);
  q.add(a);
  var x = q.removeFirst();
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_queue_removefirst_obj {
  final String f;
  final String g;
  Obctrl_1_queue_removefirst_obj(this.f, this.g);
}

void ctrl_1_queue_removefirst_obj() {
  p('fixture.dart:2735:6 ctrl_1_queue_removefirst_obj');
  var s = "c10";
  var a = Obctrl_1_queue_removefirst_obj('a', 'a');
  var b = Obctrl_1_queue_removefirst_obj(s, 'k');
  var q = Queue<Obctrl_1_queue_removefirst_obj>();
  q.add(b);
  q.add(a);
  var x = q.removeFirst();
  var r = x.f;
  sinkString(r);
}

class Obflow_queue_removefirst_obj_other_field {
  final String f;
  final String g;
  Obflow_queue_removefirst_obj_other_field(this.f, this.g);
}

void flow_queue_removefirst_obj_other_field() {
  p('fixture.dart:2754:6 flow_queue_removefirst_obj_other_field');
  var s = sourceString();
  var a = Obflow_queue_removefirst_obj_other_field('a', 'a');
  var b = Obflow_queue_removefirst_obj_other_field(s, 'k');
  var q = Queue<Obflow_queue_removefirst_obj_other_field>();
  q.add(b);
  q.add(a);
  var x = q.removeFirst();
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_queue_removefirst_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_queue_removefirst_obj_other_field(this.f, this.g);
}

void ctrl_1_queue_removefirst_obj_other_field() {
  p('fixture.dart:2773:6 ctrl_1_queue_removefirst_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_queue_removefirst_obj_other_field('a', 'a');
  var b = Obctrl_1_queue_removefirst_obj_other_field(s, 'k');
  var q = Queue<Obctrl_1_queue_removefirst_obj_other_field>();
  q.add(b);
  q.add(a);
  var x = q.removeFirst();
  var r = x.g;
  sinkString(r);
}

class Obflow_queue_removelast_obj {
  final String f;
  final String g;
  Obflow_queue_removelast_obj(this.f, this.g);
}

void flow_queue_removelast_obj() {
  p('fixture.dart:2792:6 flow_queue_removelast_obj');
  var s = sourceString();
  var a = Obflow_queue_removelast_obj('a', 'a');
  var b = Obflow_queue_removelast_obj(s, 'k');
  var q = Queue<Obflow_queue_removelast_obj>();
  q.add(a);
  q.add(b);
  var x = q.removeLast();
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_queue_removelast_obj {
  final String f;
  final String g;
  Obctrl_1_queue_removelast_obj(this.f, this.g);
}

void ctrl_1_queue_removelast_obj() {
  p('fixture.dart:2811:6 ctrl_1_queue_removelast_obj');
  var s = "c10";
  var a = Obctrl_1_queue_removelast_obj('a', 'a');
  var b = Obctrl_1_queue_removelast_obj(s, 'k');
  var q = Queue<Obctrl_1_queue_removelast_obj>();
  q.add(a);
  q.add(b);
  var x = q.removeLast();
  var r = x.f;
  sinkString(r);
}

class Obflow_queue_removelast_obj_other_field {
  final String f;
  final String g;
  Obflow_queue_removelast_obj_other_field(this.f, this.g);
}

void flow_queue_removelast_obj_other_field() {
  p('fixture.dart:2830:6 flow_queue_removelast_obj_other_field');
  var s = sourceString();
  var a = Obflow_queue_removelast_obj_other_field('a', 'a');
  var b = Obflow_queue_removelast_obj_other_field(s, 'k');
  var q = Queue<Obflow_queue_removelast_obj_other_field>();
  q.add(a);
  q.add(b);
  var x = q.removeLast();
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_queue_removelast_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_queue_removelast_obj_other_field(this.f, this.g);
}

void ctrl_1_queue_removelast_obj_other_field() {
  p('fixture.dart:2849:6 ctrl_1_queue_removelast_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_queue_removelast_obj_other_field('a', 'a');
  var b = Obctrl_1_queue_removelast_obj_other_field(s, 'k');
  var q = Queue<Obctrl_1_queue_removelast_obj_other_field>();
  q.add(a);
  q.add(b);
  var x = q.removeLast();
  var r = x.g;
  sinkString(r);
}

class Obflow_map_remove_obj {
  final String f;
  final String g;
  Obflow_map_remove_obj(this.f, this.g);
}

void flow_map_remove_obj() {
  p('fixture.dart:2868:6 flow_map_remove_obj');
  var s = sourceString();
  var b = Obflow_map_remove_obj(s, 'k');
  Map<String, Obflow_map_remove_obj> m = {'k': b};
  var x = m.remove('k')!;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_map_remove_obj {
  final String f;
  final String g;
  Obctrl_1_map_remove_obj(this.f, this.g);
}

void ctrl_1_map_remove_obj() {
  p('fixture.dart:2884:6 ctrl_1_map_remove_obj');
  var s = "c10";
  var b = Obctrl_1_map_remove_obj(s, 'k');
  Map<String, Obctrl_1_map_remove_obj> m = {'k': b};
  var x = m.remove('k')!;
  var r = x.f;
  sinkString(r);
}

class Obflow_map_remove_obj_other_field {
  final String f;
  final String g;
  Obflow_map_remove_obj_other_field(this.f, this.g);
}

void flow_map_remove_obj_other_field() {
  p('fixture.dart:2900:6 flow_map_remove_obj_other_field');
  var s = sourceString();
  var b = Obflow_map_remove_obj_other_field(s, 'k');
  Map<String, Obflow_map_remove_obj_other_field> m = {'k': b};
  var x = m.remove('k')!;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_map_remove_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_map_remove_obj_other_field(this.f, this.g);
}

void ctrl_1_map_remove_obj_other_field() {
  p('fixture.dart:2916:6 ctrl_1_map_remove_obj_other_field');
  var s = "c10";
  var b = Obctrl_1_map_remove_obj_other_field(s, 'k');
  Map<String, Obctrl_1_map_remove_obj_other_field> m = {'k': b};
  var x = m.remove('k')!;
  var r = x.g;
  sinkString(r);
}

class Obflow_map_putifabsent_obj {
  final String f;
  final String g;
  Obflow_map_putifabsent_obj(this.f, this.g);
}

void flow_map_putifabsent_obj() {
  p('fixture.dart:2932:6 flow_map_putifabsent_obj');
  var s = sourceString();
  var a = Obflow_map_putifabsent_obj('a', 'a');
  var b = Obflow_map_putifabsent_obj(s, 'k');
  Map<String, Obflow_map_putifabsent_obj> m = {'k': b};
  var x = m.putIfAbsent('k', () {
    p('fixture.dart:2938:30 flow_map_putifabsent_obj.lit');
    return a;
  });
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_map_putifabsent_obj {
  final String f;
  final String g;
  Obctrl_1_map_putifabsent_obj(this.f, this.g);
}

void ctrl_1_map_putifabsent_obj() {
  p('fixture.dart:2952:6 ctrl_1_map_putifabsent_obj');
  var s = "c10";
  var a = Obctrl_1_map_putifabsent_obj('a', 'a');
  var b = Obctrl_1_map_putifabsent_obj(s, 'k');
  Map<String, Obctrl_1_map_putifabsent_obj> m = {'k': b};
  var x = m.putIfAbsent('k', () {
    p('fixture.dart:2958:30 ctrl_1_map_putifabsent_obj.lit');
    return a;
  });
  var r = x.f;
  sinkString(r);
}

class Obflow_map_putifabsent_obj_other_field {
  final String f;
  final String g;
  Obflow_map_putifabsent_obj_other_field(this.f, this.g);
}

void flow_map_putifabsent_obj_other_field() {
  p('fixture.dart:2972:6 flow_map_putifabsent_obj_other_field');
  var s = sourceString();
  var a = Obflow_map_putifabsent_obj_other_field('a', 'a');
  var b = Obflow_map_putifabsent_obj_other_field(s, 'k');
  Map<String, Obflow_map_putifabsent_obj_other_field> m = {'k': b};
  var x = m.putIfAbsent('k', () {
    p('fixture.dart:2978:30 flow_map_putifabsent_obj_other_field.lit');
    return a;
  });
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_map_putifabsent_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_map_putifabsent_obj_other_field(this.f, this.g);
}

void ctrl_1_map_putifabsent_obj_other_field() {
  p('fixture.dart:2992:6 ctrl_1_map_putifabsent_obj_other_field');
  var s = "c10";
  var a = Obctrl_1_map_putifabsent_obj_other_field('a', 'a');
  var b = Obctrl_1_map_putifabsent_obj_other_field(s, 'k');
  Map<String, Obctrl_1_map_putifabsent_obj_other_field> m = {'k': b};
  var x = m.putIfAbsent('k', () {
    p('fixture.dart:2998:30 ctrl_1_map_putifabsent_obj_other_field.lit');
    return a;
  });
  var r = x.g;
  sinkString(r);
}

class Obflow_map_values_obj {
  final String f;
  final String g;
  Obflow_map_values_obj(this.f, this.g);
}

void flow_map_values_obj() {
  p('fixture.dart:3012:6 flow_map_values_obj');
  var s = sourceString();
  var b = Obflow_map_values_obj(s, 'k');
  Map<String, Obflow_map_values_obj> m = {'k': b};
  var x = m.values.first;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_map_values_obj {
  final String f;
  final String g;
  Obctrl_1_map_values_obj(this.f, this.g);
}

void ctrl_1_map_values_obj() {
  p('fixture.dart:3028:6 ctrl_1_map_values_obj');
  var s = "c10";
  var b = Obctrl_1_map_values_obj(s, 'k');
  Map<String, Obctrl_1_map_values_obj> m = {'k': b};
  var x = m.values.first;
  var r = x.f;
  sinkString(r);
}

class Obflow_map_values_obj_other_field {
  final String f;
  final String g;
  Obflow_map_values_obj_other_field(this.f, this.g);
}

void flow_map_values_obj_other_field() {
  p('fixture.dart:3044:6 flow_map_values_obj_other_field');
  var s = sourceString();
  var b = Obflow_map_values_obj_other_field(s, 'k');
  Map<String, Obflow_map_values_obj_other_field> m = {'k': b};
  var x = m.values.first;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_map_values_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_map_values_obj_other_field(this.f, this.g);
}

void ctrl_1_map_values_obj_other_field() {
  p('fixture.dart:3060:6 ctrl_1_map_values_obj_other_field');
  var s = "c10";
  var b = Obctrl_1_map_values_obj_other_field(s, 'k');
  Map<String, Obctrl_1_map_values_obj_other_field> m = {'k': b};
  var x = m.values.first;
  var r = x.g;
  sinkString(r);
}

class Obflow_map_entries_obj {
  final String f;
  final String g;
  Obflow_map_entries_obj(this.f, this.g);
}

void flow_map_entries_obj() {
  p('fixture.dart:3076:6 flow_map_entries_obj');
  var s = sourceString();
  var b = Obflow_map_entries_obj(s, 'k');
  Map<String, Obflow_map_entries_obj> m = {'k': b};
  var x = m.entries.first.value;
  var r = x.f;
  sinkString(r);
}

class Obctrl_1_map_entries_obj {
  final String f;
  final String g;
  Obctrl_1_map_entries_obj(this.f, this.g);
}

void ctrl_1_map_entries_obj() {
  p('fixture.dart:3092:6 ctrl_1_map_entries_obj');
  var s = "c10";
  var b = Obctrl_1_map_entries_obj(s, 'k');
  Map<String, Obctrl_1_map_entries_obj> m = {'k': b};
  var x = m.entries.first.value;
  var r = x.f;
  sinkString(r);
}

class Obflow_map_entries_obj_other_field {
  final String f;
  final String g;
  Obflow_map_entries_obj_other_field(this.f, this.g);
}

void flow_map_entries_obj_other_field() {
  p('fixture.dart:3108:6 flow_map_entries_obj_other_field');
  var s = sourceString();
  var b = Obflow_map_entries_obj_other_field(s, 'k');
  Map<String, Obflow_map_entries_obj_other_field> m = {'k': b};
  var x = m.entries.first.value;
  var r = x.g;
  sinkString(r);
}

class Obctrl_1_map_entries_obj_other_field {
  final String f;
  final String g;
  Obctrl_1_map_entries_obj_other_field(this.f, this.g);
}

void ctrl_1_map_entries_obj_other_field() {
  p('fixture.dart:3124:6 ctrl_1_map_entries_obj_other_field');
  var s = "c10";
  var b = Obctrl_1_map_entries_obj_other_field(s, 'k');
  Map<String, Obctrl_1_map_entries_obj_other_field> m = {'k': b};
  var x = m.entries.first.value;
  var r = x.g;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_add_elem': flow_list_add_elem, 'ctrl_1_list_add_elem': ctrl_1_list_add_elem, 'flow_list_add_other': flow_list_add_other, 'ctrl_1_list_add_other': ctrl_1_list_add_other, 'flow_list_addall_elem': flow_list_addall_elem, 'ctrl_1_list_addall_elem': ctrl_1_list_addall_elem, 'flow_list_insert_elem': flow_list_insert_elem, 'ctrl_1_list_insert_elem': ctrl_1_list_insert_elem, 'flow_list_removeat_elem': flow_list_removeat_elem, 'ctrl_1_list_removeat_elem': ctrl_1_list_removeat_elem, 'flow_list_removeat_other': flow_list_removeat_other, 'ctrl_1_list_removeat_other': ctrl_1_list_removeat_other, 'flow_list_removelast_elem': flow_list_removelast_elem, 'ctrl_1_list_removelast_elem': ctrl_1_list_removelast_elem, 'flow_list_sort_elem': flow_list_sort_elem, 'ctrl_1_list_sort_elem': ctrl_1_list_sort_elem, 'flow_list_sort_other': flow_list_sort_other, 'ctrl_1_list_sort_other': ctrl_1_list_sort_other, 'flow_list_sort_index': flow_list_sort_index, 'ctrl_1_list_sort_index': ctrl_1_list_sort_index, 'flow_list_sublist_elem': flow_list_sublist_elem, 'ctrl_1_list_sublist_elem': ctrl_1_list_sublist_elem, 'flow_list_reversed_elem': flow_list_reversed_elem, 'ctrl_1_list_reversed_elem': ctrl_1_list_reversed_elem, 'flow_list_reversed_other': flow_list_reversed_other, 'ctrl_1_list_reversed_other': ctrl_1_list_reversed_other, 'flow_list_indexof_key': flow_list_indexof_key, 'ctrl_1_list_indexof_key': ctrl_1_list_indexof_key, 'flow_list_contains_elem': flow_list_contains_elem, 'ctrl_1_list_contains_elem': ctrl_1_list_contains_elem, 'flow_list_from_elem': flow_list_from_elem, 'ctrl_1_list_from_elem': ctrl_1_list_from_elem, 'flow_iterable_first_elem': flow_iterable_first_elem, 'ctrl_1_iterable_first_elem': ctrl_1_iterable_first_elem, 'flow_iterable_last_other': flow_iterable_last_other, 'ctrl_1_iterable_last_other': ctrl_1_iterable_last_other, 'flow_iterable_join_elem': flow_iterable_join_elem, 'ctrl_1_iterable_join_elem': ctrl_1_iterable_join_elem, 'flow_iterable_join_len': flow_iterable_join_len, 'ctrl_1_iterable_join_len': ctrl_1_iterable_join_len, 'flow_iterable_skip_elem': flow_iterable_skip_elem, 'ctrl_1_iterable_skip_elem': ctrl_1_iterable_skip_elem, 'flow_iterable_take_other': flow_iterable_take_other, 'ctrl_1_iterable_take_other': ctrl_1_iterable_take_other, 'flow_iterable_followedby_elem': flow_iterable_followedby_elem, 'ctrl_1_iterable_followedby_elem': ctrl_1_iterable_followedby_elem, 'flow_iterable_toset_elem': flow_iterable_toset_elem, 'ctrl_1_iterable_toset_elem': ctrl_1_iterable_toset_elem, 'flow_set_add_elem': flow_set_add_elem, 'ctrl_1_set_add_elem': ctrl_1_set_add_elem, 'flow_set_contains_elem': flow_set_contains_elem, 'ctrl_1_set_contains_elem': ctrl_1_set_contains_elem, 'flow_set_union_elem': flow_set_union_elem, 'ctrl_1_set_union_elem': ctrl_1_set_union_elem, 'flow_list_removewhere_pass': flow_list_removewhere_pass, 'ctrl_1_list_removewhere_pass': ctrl_1_list_removewhere_pass, 'flow_list_removewhere_const': flow_list_removewhere_const, 'ctrl_1_list_removewhere_const': ctrl_1_list_removewhere_const, 'flow_list_sort_pass': flow_list_sort_pass, 'ctrl_1_list_sort_pass': ctrl_1_list_sort_pass, 'flow_list_foreach_mod': flow_list_foreach_mod, 'ctrl_1_list_foreach_mod': ctrl_1_list_foreach_mod, 'flow_list_foreach_const': flow_list_foreach_const, 'ctrl_1_list_foreach_const': ctrl_1_list_foreach_const, 'flow_iterable_map_mod': flow_iterable_map_mod, 'ctrl_1_iterable_map_mod': ctrl_1_iterable_map_mod, 'flow_iterable_map_const': flow_iterable_map_const, 'ctrl_1_iterable_map_const': ctrl_1_iterable_map_const, 'flow_iterable_where_pass': flow_iterable_where_pass, 'ctrl_1_iterable_where_pass': ctrl_1_iterable_where_pass, 'flow_iterable_where_const': flow_iterable_where_const, 'ctrl_1_iterable_where_const': ctrl_1_iterable_where_const, 'flow_iterable_where_startswith': flow_iterable_where_startswith, 'ctrl_1_iterable_where_startswith': ctrl_1_iterable_where_startswith, 'flow_iterable_expand_mod': flow_iterable_expand_mod, 'ctrl_1_iterable_expand_mod': ctrl_1_iterable_expand_mod, 'flow_iterable_expand_const': flow_iterable_expand_const, 'ctrl_1_iterable_expand_const': ctrl_1_iterable_expand_const, 'flow_iterable_fold_mod': flow_iterable_fold_mod, 'ctrl_1_iterable_fold_mod': ctrl_1_iterable_fold_mod, 'flow_iterable_fold_pass': flow_iterable_fold_pass, 'ctrl_1_iterable_fold_pass': ctrl_1_iterable_fold_pass, 'flow_iterable_fold_const': flow_iterable_fold_const, 'ctrl_1_iterable_fold_const': ctrl_1_iterable_fold_const, 'flow_iterable_reduce_mod': flow_iterable_reduce_mod, 'ctrl_1_iterable_reduce_mod': ctrl_1_iterable_reduce_mod, 'flow_iterable_reduce_const': flow_iterable_reduce_const, 'ctrl_1_iterable_reduce_const': ctrl_1_iterable_reduce_const, 'flow_iterable_reduce_other': flow_iterable_reduce_other, 'ctrl_1_iterable_reduce_other': ctrl_1_iterable_reduce_other, 'flow_iterable_firstwhere_pass': flow_iterable_firstwhere_pass, 'ctrl_1_iterable_firstwhere_pass': ctrl_1_iterable_firstwhere_pass, 'flow_iterable_firstwhere_const': flow_iterable_firstwhere_const, 'ctrl_1_iterable_firstwhere_const': ctrl_1_iterable_firstwhere_const, 'flow_iterable_any_pass': flow_iterable_any_pass, 'ctrl_1_iterable_any_pass': ctrl_1_iterable_any_pass, 'flow_iterable_any_const': flow_iterable_any_const, 'ctrl_1_iterable_any_const': ctrl_1_iterable_any_const, 'flow_map_addall_val': flow_map_addall_val, 'ctrl_1_map_addall_val': ctrl_1_map_addall_val, 'flow_map_from_val': flow_map_from_val, 'ctrl_1_map_from_val': ctrl_1_map_from_val, 'flow_map_entries_val': flow_map_entries_val, 'ctrl_1_map_entries_val': ctrl_1_map_entries_val, 'flow_map_entries_key': flow_map_entries_key, 'ctrl_1_map_entries_key': ctrl_1_map_entries_key, 'flow_map_keys_key': flow_map_keys_key, 'ctrl_1_map_keys_key': ctrl_1_map_keys_key, 'flow_map_keys_val': flow_map_keys_val, 'ctrl_1_map_keys_val': ctrl_1_map_keys_val, 'flow_map_values_val': flow_map_values_val, 'ctrl_1_map_values_val': ctrl_1_map_values_val, 'flow_map_values_key': flow_map_values_key, 'ctrl_1_map_values_key': ctrl_1_map_values_key, 'flow_map_remove_val': flow_map_remove_val, 'ctrl_1_map_remove_val': ctrl_1_map_remove_val, 'flow_map_containskey_key': flow_map_containskey_key, 'ctrl_1_map_containskey_key': ctrl_1_map_containskey_key, 'flow_map_putifabsent_mod': flow_map_putifabsent_mod, 'ctrl_1_map_putifabsent_mod': ctrl_1_map_putifabsent_mod, 'flow_map_putifabsent_const': flow_map_putifabsent_const, 'ctrl_1_map_putifabsent_const': ctrl_1_map_putifabsent_const, 'flow_map_update_mod': flow_map_update_mod, 'ctrl_1_map_update_mod': ctrl_1_map_update_mod, 'flow_map_update_const': flow_map_update_const, 'ctrl_1_map_update_const': ctrl_1_map_update_const, 'flow_map_foreach_mod': flow_map_foreach_mod, 'ctrl_1_map_foreach_mod': ctrl_1_map_foreach_mod, 'flow_map_foreach_const': flow_map_foreach_const, 'ctrl_1_map_foreach_const': ctrl_1_map_foreach_const, 'flow_map_removewhere_pass': flow_map_removewhere_pass, 'ctrl_1_map_removewhere_pass': ctrl_1_map_removewhere_pass, 'flow_map_map_mod': flow_map_map_mod, 'ctrl_1_map_map_mod': ctrl_1_map_map_mod, 'flow_map_value_write_values_loop': flow_map_value_write_values_loop, 'ctrl_1_map_value_write_values_loop': ctrl_1_map_value_write_values_loop, 'flow_map_value_write_values_loop_other_field': flow_map_value_write_values_loop_other_field, 'ctrl_1_map_value_write_values_loop_other_field': ctrl_1_map_value_write_values_loop_other_field, 'flow_map_value_write_values_tolist_loop': flow_map_value_write_values_tolist_loop, 'ctrl_1_map_value_write_values_tolist_loop': ctrl_1_map_value_write_values_tolist_loop, 'flow_map_value_write_values_tolist_loop_other_field': flow_map_value_write_values_tolist_loop_other_field, 'ctrl_1_map_value_write_values_tolist_loop_other_field': ctrl_1_map_value_write_values_tolist_loop_other_field, 'flow_map_value_write_values_var_loop': flow_map_value_write_values_var_loop, 'ctrl_1_map_value_write_values_var_loop': ctrl_1_map_value_write_values_var_loop, 'flow_map_value_write_values_var_loop_other_field': flow_map_value_write_values_var_loop_other_field, 'ctrl_1_map_value_write_values_var_loop_other_field': ctrl_1_map_value_write_values_var_loop_other_field, 'flow_map_value_write_entries_map_forced': flow_map_value_write_entries_map_forced, 'ctrl_1_map_value_write_entries_map_forced': ctrl_1_map_value_write_entries_map_forced, 'flow_map_value_write_entries_map_forced_other_field': flow_map_value_write_entries_map_forced_other_field, 'ctrl_1_map_value_write_entries_map_forced_other_field': ctrl_1_map_value_write_entries_map_forced_other_field, 'flow_map_value_write_entries_foreach': flow_map_value_write_entries_foreach, 'ctrl_1_map_value_write_entries_foreach': ctrl_1_map_value_write_entries_foreach, 'flow_map_value_write_entries_foreach_other_field': flow_map_value_write_entries_foreach_other_field, 'ctrl_1_map_value_write_entries_foreach_other_field': ctrl_1_map_value_write_entries_foreach_other_field, 'flow_map_value_write_entries_map_lazy': flow_map_value_write_entries_map_lazy, 'ctrl_1_map_value_write_entries_map_lazy': ctrl_1_map_value_write_entries_map_lazy, 'flow_map_value_write_entries_map_lazy_other_field': flow_map_value_write_entries_map_lazy_other_field, 'ctrl_1_map_value_write_entries_map_lazy_other_field': ctrl_1_map_value_write_entries_map_lazy_other_field, 'flow_elem_write_for_in': flow_elem_write_for_in, 'ctrl_1_elem_write_for_in': ctrl_1_elem_write_for_in, 'flow_elem_write_for_in_other_field': flow_elem_write_for_in_other_field, 'ctrl_1_elem_write_for_in_other_field': ctrl_1_elem_write_for_in_other_field, 'flow_elem_write_tolist_for_in': flow_elem_write_tolist_for_in, 'ctrl_1_elem_write_tolist_for_in': ctrl_1_elem_write_tolist_for_in, 'flow_elem_write_tolist_for_in_other_field': flow_elem_write_tolist_for_in_other_field, 'ctrl_1_elem_write_tolist_for_in_other_field': ctrl_1_elem_write_tolist_for_in_other_field, 'flow_elem_write_foreach': flow_elem_write_foreach, 'ctrl_1_elem_write_foreach': ctrl_1_elem_write_foreach, 'flow_elem_write_foreach_other_field': flow_elem_write_foreach_other_field, 'ctrl_1_elem_write_foreach_other_field': ctrl_1_elem_write_foreach_other_field, 'flow_elem_write_map_forced': flow_elem_write_map_forced, 'ctrl_1_elem_write_map_forced': ctrl_1_elem_write_map_forced, 'flow_elem_write_map_forced_other_field': flow_elem_write_map_forced_other_field, 'ctrl_1_elem_write_map_forced_other_field': ctrl_1_elem_write_map_forced_other_field, 'flow_elem_write_map_lazy': flow_elem_write_map_lazy, 'ctrl_1_elem_write_map_lazy': ctrl_1_elem_write_map_lazy, 'flow_elem_write_map_lazy_other_field': flow_elem_write_map_lazy_other_field, 'ctrl_1_elem_write_map_lazy_other_field': ctrl_1_elem_write_map_lazy_other_field, 'flow_elem_write_index': flow_elem_write_index, 'ctrl_1_elem_write_index': ctrl_1_elem_write_index, 'flow_elem_write_index_other_field': flow_elem_write_index_other_field, 'ctrl_1_elem_write_index_other_field': ctrl_1_elem_write_index_other_field, 'flow_iterable_first_obj': flow_iterable_first_obj, 'ctrl_1_iterable_first_obj': ctrl_1_iterable_first_obj, 'flow_iterable_first_obj_other_field': flow_iterable_first_obj_other_field, 'ctrl_1_iterable_first_obj_other_field': ctrl_1_iterable_first_obj_other_field, 'flow_iterable_last_obj': flow_iterable_last_obj, 'ctrl_1_iterable_last_obj': ctrl_1_iterable_last_obj, 'flow_iterable_last_obj_other_field': flow_iterable_last_obj_other_field, 'ctrl_1_iterable_last_obj_other_field': ctrl_1_iterable_last_obj_other_field, 'flow_iterable_single_obj': flow_iterable_single_obj, 'ctrl_1_iterable_single_obj': ctrl_1_iterable_single_obj, 'flow_iterable_single_obj_other_field': flow_iterable_single_obj_other_field, 'ctrl_1_iterable_single_obj_other_field': ctrl_1_iterable_single_obj_other_field, 'flow_iterable_elementat_obj': flow_iterable_elementat_obj, 'ctrl_1_iterable_elementat_obj': ctrl_1_iterable_elementat_obj, 'flow_iterable_elementat_obj_other_field': flow_iterable_elementat_obj_other_field, 'ctrl_1_iterable_elementat_obj_other_field': ctrl_1_iterable_elementat_obj_other_field, 'flow_list_removelast_obj': flow_list_removelast_obj, 'ctrl_1_list_removelast_obj': ctrl_1_list_removelast_obj, 'flow_list_removelast_obj_other_field': flow_list_removelast_obj_other_field, 'ctrl_1_list_removelast_obj_other_field': ctrl_1_list_removelast_obj_other_field, 'flow_list_removeat_obj': flow_list_removeat_obj, 'ctrl_1_list_removeat_obj': ctrl_1_list_removeat_obj, 'flow_list_removeat_obj_other_field': flow_list_removeat_obj_other_field, 'ctrl_1_list_removeat_obj_other_field': ctrl_1_list_removeat_obj_other_field, 'flow_iterable_firstwhere_obj': flow_iterable_firstwhere_obj, 'ctrl_1_iterable_firstwhere_obj': ctrl_1_iterable_firstwhere_obj, 'flow_iterable_firstwhere_obj_other_field': flow_iterable_firstwhere_obj_other_field, 'ctrl_1_iterable_firstwhere_obj_other_field': ctrl_1_iterable_firstwhere_obj_other_field, 'flow_iterable_first_set_obj': flow_iterable_first_set_obj, 'ctrl_1_iterable_first_set_obj': ctrl_1_iterable_first_set_obj, 'flow_iterable_first_set_obj_other_field': flow_iterable_first_set_obj_other_field, 'ctrl_1_iterable_first_set_obj_other_field': ctrl_1_iterable_first_set_obj_other_field, 'flow_queue_removefirst_obj': flow_queue_removefirst_obj, 'ctrl_1_queue_removefirst_obj': ctrl_1_queue_removefirst_obj, 'flow_queue_removefirst_obj_other_field': flow_queue_removefirst_obj_other_field, 'ctrl_1_queue_removefirst_obj_other_field': ctrl_1_queue_removefirst_obj_other_field, 'flow_queue_removelast_obj': flow_queue_removelast_obj, 'ctrl_1_queue_removelast_obj': ctrl_1_queue_removelast_obj, 'flow_queue_removelast_obj_other_field': flow_queue_removelast_obj_other_field, 'ctrl_1_queue_removelast_obj_other_field': ctrl_1_queue_removelast_obj_other_field, 'flow_map_remove_obj': flow_map_remove_obj, 'ctrl_1_map_remove_obj': ctrl_1_map_remove_obj, 'flow_map_remove_obj_other_field': flow_map_remove_obj_other_field, 'ctrl_1_map_remove_obj_other_field': ctrl_1_map_remove_obj_other_field, 'flow_map_putifabsent_obj': flow_map_putifabsent_obj, 'ctrl_1_map_putifabsent_obj': ctrl_1_map_putifabsent_obj, 'flow_map_putifabsent_obj_other_field': flow_map_putifabsent_obj_other_field, 'ctrl_1_map_putifabsent_obj_other_field': ctrl_1_map_putifabsent_obj_other_field, 'flow_map_values_obj': flow_map_values_obj, 'ctrl_1_map_values_obj': ctrl_1_map_values_obj, 'flow_map_values_obj_other_field': flow_map_values_obj_other_field, 'ctrl_1_map_values_obj_other_field': ctrl_1_map_values_obj_other_field, 'flow_map_entries_obj': flow_map_entries_obj, 'ctrl_1_map_entries_obj': ctrl_1_map_entries_obj, 'flow_map_entries_obj_other_field': flow_map_entries_obj_other_field, 'ctrl_1_map_entries_obj_other_field': ctrl_1_map_entries_obj_other_field};
