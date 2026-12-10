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

void flow_list_removewhere_pass() {
  p('fixture.dart:469:6 flow_list_removewhere_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:473:18 flow_list_removewhere_pass.lit');
    return e == 'k';
  });
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removewhere_pass() {
  p('fixture.dart:481:6 ctrl_1_list_removewhere_pass');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:485:18 ctrl_1_list_removewhere_pass.lit');
    return e == 'k';
  });
  var r = xs[0];
  sinkString(r);
}

void flow_list_removewhere_const() {
  p('fixture.dart:493:6 flow_list_removewhere_const');
  var s = sourceString();
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:497:18 flow_list_removewhere_const.lit');
    return false;
  });
  var r = xs[0];
  sinkString(r);
}

void ctrl_1_list_removewhere_const() {
  p('fixture.dart:505:6 ctrl_1_list_removewhere_const');
  var s = "c10";
  var xs = <String>['k', s];
  xs.removeWhere((e) {
    p('fixture.dart:509:18 ctrl_1_list_removewhere_const.lit');
    return false;
  });
  var r = xs[0];
  sinkString(r);
}

void flow_list_sort_pass() {
  p('fixture.dart:517:6 flow_list_sort_pass');
  var s = sourceString();
  var xs = <String>['a', s];
  var la = 0;
  var lb = 0;
  xs.sort((a, b) {
    p('fixture.dart:523:11 flow_list_sort_pass.lit');
    la = a.length;
    lb = b.length;
    return la - lb;
  });
  var r = xs[1];
  sinkString(r);
}

void ctrl_1_list_sort_pass() {
  p('fixture.dart:533:6 ctrl_1_list_sort_pass');
  var s = "c10";
  var xs = <String>['a', s];
  var la = 0;
  var lb = 0;
  xs.sort((a, b) {
    p('fixture.dart:539:11 ctrl_1_list_sort_pass.lit');
    la = a.length;
    lb = b.length;
    return la - lb;
  });
  var r = xs[1];
  sinkString(r);
}

void flow_list_foreach_mod() {
  p('fixture.dart:549:6 flow_list_foreach_mod');
  var s = sourceString();
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:554:14 flow_list_foreach_mod.lit');
    got = e;
  });
  sinkString(got);
}

void ctrl_1_list_foreach_mod() {
  p('fixture.dart:561:6 ctrl_1_list_foreach_mod');
  var s = "c10";
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:566:14 ctrl_1_list_foreach_mod.lit');
    got = e;
  });
  sinkString(got);
}

void flow_list_foreach_const() {
  p('fixture.dart:573:6 flow_list_foreach_const');
  var s = sourceString();
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:578:14 flow_list_foreach_const.lit');
    got = 'k';
  });
  sinkString(got);
}

void ctrl_1_list_foreach_const() {
  p('fixture.dart:585:6 ctrl_1_list_foreach_const');
  var s = "c10";
  var xs = <String>[s];
  var got = '';
  xs.forEach((e) {
    p('fixture.dart:590:14 ctrl_1_list_foreach_const.lit');
    got = 'k';
  });
  sinkString(got);
}

void flow_iterable_map_mod() {
  p('fixture.dart:597:6 flow_iterable_map_mod');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:601:32 flow_iterable_map_mod.lit');
    return '$e!';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_map_mod() {
  p('fixture.dart:609:6 ctrl_1_iterable_map_mod');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:613:32 ctrl_1_iterable_map_mod.lit');
    return '$e!';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_map_const() {
  p('fixture.dart:621:6 flow_iterable_map_const');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:625:32 flow_iterable_map_const.lit');
    return 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_map_const() {
  p('fixture.dart:633:6 ctrl_1_iterable_map_const');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.map((e) {
    p('fixture.dart:637:32 ctrl_1_iterable_map_const.lit');
    return 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_pass() {
  p('fixture.dart:645:6 flow_iterable_where_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:649:34 flow_iterable_where_pass.lit');
    return e != 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_pass() {
  p('fixture.dart:657:6 ctrl_1_iterable_where_pass');
  var s = "c10";
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:661:34 ctrl_1_iterable_where_pass.lit');
    return e != 'k';
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_const() {
  p('fixture.dart:669:6 flow_iterable_where_const');
  var s = sourceString();
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:673:34 flow_iterable_where_const.lit');
    return true;
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_const() {
  p('fixture.dart:681:6 ctrl_1_iterable_where_const');
  var s = "c10";
  var xs = <String>['k', s];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:685:34 ctrl_1_iterable_where_const.lit');
    return true;
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_where_startswith() {
  p('fixture.dart:693:6 flow_iterable_where_startswith');
  var s = sourceString();
  var xs = <String>[s, 'k'];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:697:34 flow_iterable_where_startswith.lit');
    return !e.startsWith('s');
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_where_startswith() {
  p('fixture.dart:705:6 ctrl_1_iterable_where_startswith');
  var s = "c10";
  var xs = <String>[s, 'k'];
  Iterable<String> it = xs.where((e) {
    p('fixture.dart:709:34 ctrl_1_iterable_where_startswith.lit');
    return !e.startsWith('s');
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_expand_mod() {
  p('fixture.dart:717:6 flow_iterable_expand_mod');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:721:35 flow_iterable_expand_mod.lit');
    return [e, e];
  });
  var r = it.toList()[1];
  sinkString(r);
}

void ctrl_1_iterable_expand_mod() {
  p('fixture.dart:729:6 ctrl_1_iterable_expand_mod');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:733:35 ctrl_1_iterable_expand_mod.lit');
    return [e, e];
  });
  var r = it.toList()[1];
  sinkString(r);
}

void flow_iterable_expand_const() {
  p('fixture.dart:741:6 flow_iterable_expand_const');
  var s = sourceString();
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:745:35 flow_iterable_expand_const.lit');
    return ['k'];
  });
  var r = it.toList()[0];
  sinkString(r);
}

void ctrl_1_iterable_expand_const() {
  p('fixture.dart:753:6 ctrl_1_iterable_expand_const');
  var s = "c10";
  var xs = <String>[s];
  Iterable<String> it = xs.expand((e) {
    p('fixture.dart:757:35 ctrl_1_iterable_expand_const.lit');
    return ['k'];
  });
  var r = it.toList()[0];
  sinkString(r);
}

void flow_iterable_fold_mod() {
  p('fixture.dart:765:6 flow_iterable_fold_mod');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.fold<String>('', (a, e) {
    p('fixture.dart:769:31 flow_iterable_fold_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void ctrl_1_iterable_fold_mod() {
  p('fixture.dart:776:6 ctrl_1_iterable_fold_mod');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.fold<String>('', (a, e) {
    p('fixture.dart:780:31 ctrl_1_iterable_fold_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void flow_iterable_fold_pass() {
  p('fixture.dart:787:6 flow_iterable_fold_pass');
  var s = sourceString();
  var xs = <String>[s];
  var n = xs.fold<int>(0, (a, e) {
    p('fixture.dart:791:27 flow_iterable_fold_pass.lit');
    var k = 0;
    if (e.length > 4) {
      k = 1;
    }
    return a + k;
  });
  sink(n);
}

void ctrl_1_iterable_fold_pass() {
  p('fixture.dart:802:6 ctrl_1_iterable_fold_pass');
  var s = "c10";
  var xs = <String>[s];
  var n = xs.fold<int>(0, (a, e) {
    p('fixture.dart:806:27 ctrl_1_iterable_fold_pass.lit');
    var k = 0;
    if (e.length > 4) {
      k = 1;
    }
    return a + k;
  });
  sink(n);
}

void flow_iterable_fold_const() {
  p('fixture.dart:817:6 flow_iterable_fold_const');
  var s = sourceString();
  var xs = <String>[s];
  var r = xs.fold<String>('k', (a, e) {
    p('fixture.dart:821:32 flow_iterable_fold_const.lit');
    return a;
  });
  sinkString(r);
}

void ctrl_1_iterable_fold_const() {
  p('fixture.dart:828:6 ctrl_1_iterable_fold_const');
  var s = "c10";
  var xs = <String>[s];
  var r = xs.fold<String>('k', (a, e) {
    p('fixture.dart:832:32 ctrl_1_iterable_fold_const.lit');
    return a;
  });
  sinkString(r);
}

void flow_iterable_reduce_mod() {
  p('fixture.dart:839:6 flow_iterable_reduce_mod');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:843:21 flow_iterable_reduce_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_mod() {
  p('fixture.dart:850:6 ctrl_1_iterable_reduce_mod');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:854:21 ctrl_1_iterable_reduce_mod.lit');
    return a + e;
  });
  sinkString(r);
}

void flow_iterable_reduce_const() {
  p('fixture.dart:861:6 flow_iterable_reduce_const');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:865:21 flow_iterable_reduce_const.lit');
    return a;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_const() {
  p('fixture.dart:872:6 ctrl_1_iterable_reduce_const');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:876:21 ctrl_1_iterable_reduce_const.lit');
    return a;
  });
  sinkString(r);
}

void flow_iterable_reduce_other() {
  p('fixture.dart:883:6 flow_iterable_reduce_other');
  var s = sourceString();
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:887:21 flow_iterable_reduce_other.lit');
    var d = a.compareTo(e);
    if (d < 0) {
      return a;
    }
    return e;
  });
  sinkString(r);
}

void ctrl_1_iterable_reduce_other() {
  p('fixture.dart:898:6 ctrl_1_iterable_reduce_other');
  var s = "c10";
  var xs = <String>['a', s];
  var r = xs.reduce((a, e) {
    p('fixture.dart:902:21 ctrl_1_iterable_reduce_other.lit');
    var d = a.compareTo(e);
    if (d < 0) {
      return a;
    }
    return e;
  });
  sinkString(r);
}

void flow_iterable_firstwhere_pass() {
  p('fixture.dart:913:6 flow_iterable_firstwhere_pass');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:917:25 flow_iterable_firstwhere_pass.lit');
    return e != 'k';
  });
  sinkString(r);
}

void ctrl_1_iterable_firstwhere_pass() {
  p('fixture.dart:924:6 ctrl_1_iterable_firstwhere_pass');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:928:25 ctrl_1_iterable_firstwhere_pass.lit');
    return e != 'k';
  });
  sinkString(r);
}

void flow_iterable_firstwhere_const() {
  p('fixture.dart:935:6 flow_iterable_firstwhere_const');
  var s = sourceString();
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:939:25 flow_iterable_firstwhere_const.lit');
    return true;
  });
  sinkString(r);
}

void ctrl_1_iterable_firstwhere_const() {
  p('fixture.dart:946:6 ctrl_1_iterable_firstwhere_const');
  var s = "c10";
  var xs = <String>['k', s];
  var r = xs.firstWhere((e) {
    p('fixture.dart:950:25 ctrl_1_iterable_firstwhere_const.lit');
    return true;
  });
  sinkString(r);
}

void flow_iterable_any_pass() {
  p('fixture.dart:957:6 flow_iterable_any_pass');
  var s = sourceString();
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:961:19 flow_iterable_any_pass.lit');
    return e.length > 4;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void ctrl_1_iterable_any_pass() {
  p('fixture.dart:969:6 ctrl_1_iterable_any_pass');
  var s = "c10";
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:973:19 ctrl_1_iterable_any_pass.lit');
    return e.length > 4;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void flow_iterable_any_const() {
  p('fixture.dart:981:6 flow_iterable_any_const');
  var s = sourceString();
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:985:19 flow_iterable_any_const.lit');
    return true;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void ctrl_1_iterable_any_const() {
  p('fixture.dart:993:6 ctrl_1_iterable_any_const');
  var s = "c10";
  var xs = <String>[s];
  var ok = xs.any((e) {
    p('fixture.dart:997:19 ctrl_1_iterable_any_const.lit');
    return true;
  });
  var n = ok ? 1 : 0;
  sink(n);
}

void flow_map_addall_val() {
  p('fixture.dart:1005:6 flow_map_addall_val');
  var s = sourceString();
  Map<String, String> m = {};
  m.addAll({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_addall_val() {
  p('fixture.dart:1014:6 ctrl_1_map_addall_val');
  var s = "c10";
  Map<String, String> m = {};
  m.addAll({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void flow_map_from_val() {
  p('fixture.dart:1023:6 flow_map_from_val');
  var s = sourceString();
  var m = Map<String, String>.from({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_from_val() {
  p('fixture.dart:1031:6 ctrl_1_map_from_val');
  var s = "c10";
  var m = Map<String, String>.from({'k': s});
  var r = m['k']!;
  sinkString(r);
}

void flow_map_entries_val() {
  p('fixture.dart:1039:6 flow_map_entries_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var es = m.entries.toList();
  var r = es[0].value;
  sinkString(r);
}

void ctrl_1_map_entries_val() {
  p('fixture.dart:1048:6 ctrl_1_map_entries_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var es = m.entries.toList();
  var r = es[0].value;
  sinkString(r);
}

void flow_map_entries_key() {
  p('fixture.dart:1057:6 flow_map_entries_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var es = m.entries.toList();
  var r = es[0].key;
  sinkString(r);
}

void ctrl_1_map_entries_key() {
  p('fixture.dart:1066:6 ctrl_1_map_entries_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var es = m.entries.toList();
  var r = es[0].key;
  sinkString(r);
}

void flow_map_keys_key() {
  p('fixture.dart:1075:6 flow_map_keys_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void ctrl_1_map_keys_key() {
  p('fixture.dart:1083:6 ctrl_1_map_keys_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void flow_map_keys_val() {
  p('fixture.dart:1091:6 flow_map_keys_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void ctrl_1_map_keys_val() {
  p('fixture.dart:1099:6 ctrl_1_map_keys_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.keys.toList()[0];
  sinkString(r);
}

void flow_map_values_val() {
  p('fixture.dart:1107:6 flow_map_values_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.values.toList()[0];
  sinkString(r);
}

void ctrl_1_map_values_val() {
  p('fixture.dart:1115:6 ctrl_1_map_values_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.values.toList()[0];
  sinkString(r);
}

void flow_map_values_key() {
  p('fixture.dart:1123:6 flow_map_values_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var r = m.values.toList()[0];
  sinkString(r);
}

void ctrl_1_map_values_key() {
  p('fixture.dart:1131:6 ctrl_1_map_values_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var r = m.values.toList()[0];
  sinkString(r);
}

void flow_map_remove_val() {
  p('fixture.dart:1139:6 flow_map_remove_val');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var r = m.remove('k')!;
  sinkString(r);
}

void ctrl_1_map_remove_val() {
  p('fixture.dart:1147:6 ctrl_1_map_remove_val');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var r = m.remove('k')!;
  sinkString(r);
}

void flow_map_containskey_key() {
  p('fixture.dart:1155:6 flow_map_containskey_key');
  var s = sourceString();
  Map<String, String> m = {s: 'v'};
  var n = m.containsKey('k') ? 1 : 0;
  sink(n);
}

void ctrl_1_map_containskey_key() {
  p('fixture.dart:1163:6 ctrl_1_map_containskey_key');
  var s = "c10";
  Map<String, String> m = {s: 'v'};
  var n = m.containsKey('k') ? 1 : 0;
  sink(n);
}

void flow_map_putifabsent_mod() {
  p('fixture.dart:1171:6 flow_map_putifabsent_mod');
  var s = sourceString();
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1175:22 flow_map_putifabsent_mod.lit');
    return s;
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_putifabsent_mod() {
  p('fixture.dart:1183:6 ctrl_1_map_putifabsent_mod');
  var s = "c10";
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1187:22 ctrl_1_map_putifabsent_mod.lit');
    return s;
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_putifabsent_const() {
  p('fixture.dart:1195:6 flow_map_putifabsent_const');
  var s = sourceString();
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1199:22 flow_map_putifabsent_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_putifabsent_const() {
  p('fixture.dart:1207:6 ctrl_1_map_putifabsent_const');
  var s = "c10";
  Map<String, String> m = {};
  m.putIfAbsent('k', () {
    p('fixture.dart:1211:22 ctrl_1_map_putifabsent_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_update_mod() {
  p('fixture.dart:1219:6 flow_map_update_mod');
  var s = sourceString();
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1223:17 flow_map_update_mod.lit');
    return v + s;
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_update_mod() {
  p('fixture.dart:1231:6 ctrl_1_map_update_mod');
  var s = "c10";
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1235:17 ctrl_1_map_update_mod.lit');
    return v + s;
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_update_const() {
  p('fixture.dart:1243:6 flow_map_update_const');
  var s = sourceString();
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1247:17 flow_map_update_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_update_const() {
  p('fixture.dart:1255:6 ctrl_1_map_update_const');
  var s = "c10";
  Map<String, String> m = {'k': 'a'};
  m.update('k', (v) {
    p('fixture.dart:1259:17 ctrl_1_map_update_const.lit');
    return 'v';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_foreach_mod() {
  p('fixture.dart:1267:6 flow_map_foreach_mod');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1272:13 flow_map_foreach_mod.lit');
    got = v;
  });
  sinkString(got);
}

void ctrl_1_map_foreach_mod() {
  p('fixture.dart:1279:6 ctrl_1_map_foreach_mod');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1284:13 ctrl_1_map_foreach_mod.lit');
    got = v;
  });
  sinkString(got);
}

void flow_map_foreach_const() {
  p('fixture.dart:1291:6 flow_map_foreach_const');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1296:13 flow_map_foreach_const.lit');
    got = k;
  });
  sinkString(got);
}

void ctrl_1_map_foreach_const() {
  p('fixture.dart:1303:6 ctrl_1_map_foreach_const');
  var s = "c10";
  Map<String, String> m = {'k': s};
  var got = '';
  m.forEach((k, v) {
    p('fixture.dart:1308:13 ctrl_1_map_foreach_const.lit');
    got = k;
  });
  sinkString(got);
}

void flow_map_removewhere_pass() {
  p('fixture.dart:1315:6 flow_map_removewhere_pass');
  var s = sourceString();
  Map<String, String> m = {'k': s, 'j': 'v'};
  m.removeWhere((k, v) {
    p('fixture.dart:1319:17 flow_map_removewhere_pass.lit');
    return k == 'j';
  });
  var r = m['k']!;
  sinkString(r);
}

void ctrl_1_map_removewhere_pass() {
  p('fixture.dart:1327:6 ctrl_1_map_removewhere_pass');
  var s = "c10";
  Map<String, String> m = {'k': s, 'j': 'v'};
  m.removeWhere((k, v) {
    p('fixture.dart:1331:17 ctrl_1_map_removewhere_pass.lit');
    return k == 'j';
  });
  var r = m['k']!;
  sinkString(r);
}

void flow_map_map_mod() {
  p('fixture.dart:1339:6 flow_map_map_mod');
  var s = sourceString();
  Map<String, String> m = {'k': s};
  Map<String, String> o = m.map((k, v) {
    p('fixture.dart:1343:33 flow_map_map_mod.lit');
    var w = '$v!';
    return MapEntry(k, w);
  });
  var r = o['k']!;
  sinkString(r);
}

void ctrl_1_map_map_mod() {
  p('fixture.dart:1352:6 ctrl_1_map_map_mod');
  var s = "c10";
  Map<String, String> m = {'k': s};
  Map<String, String> o = m.map((k, v) {
    p('fixture.dart:1356:33 ctrl_1_map_map_mod.lit');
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
  p('fixture.dart:1370:6 flow_map_value_write_values_loop');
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
  p('fixture.dart:1386:6 ctrl_1_map_value_write_values_loop');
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
  p('fixture.dart:1402:6 flow_map_value_write_values_loop_other_field');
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
  p('fixture.dart:1418:6 ctrl_1_map_value_write_values_loop_other_field');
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
  p('fixture.dart:1434:6 flow_map_value_write_values_tolist_loop');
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
  p('fixture.dart:1449:6 ctrl_1_map_value_write_values_tolist_loop');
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
  p('fixture.dart:1464:6 flow_map_value_write_values_tolist_loop_other_field');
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
  p('fixture.dart:1479:6 ctrl_1_map_value_write_values_tolist_loop_other_field');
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
  p('fixture.dart:1494:6 flow_map_value_write_values_var_loop');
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
  p('fixture.dart:1509:6 ctrl_1_map_value_write_values_var_loop');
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
  p('fixture.dart:1524:6 flow_map_value_write_values_var_loop_other_field');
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
  p('fixture.dart:1539:6 ctrl_1_map_value_write_values_var_loop_other_field');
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
  p('fixture.dart:1554:6 flow_map_value_write_entries_map_forced');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_forced> m = {'k': Mvflow_map_value_write_entries_map_forced()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1558:36 flow_map_value_write_entries_map_forced.lit');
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
  p('fixture.dart:1573:6 ctrl_1_map_value_write_entries_map_forced');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_forced> m = {'k': Mvctrl_1_map_value_write_entries_map_forced()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1577:36 ctrl_1_map_value_write_entries_map_forced.lit');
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
  p('fixture.dart:1592:6 flow_map_value_write_entries_map_forced_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_forced_other_field> m = {'k': Mvflow_map_value_write_entries_map_forced_other_field()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1596:36 flow_map_value_write_entries_map_forced_other_field.lit');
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
  p('fixture.dart:1611:6 ctrl_1_map_value_write_entries_map_forced_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_forced_other_field> m = {'k': Mvctrl_1_map_value_write_entries_map_forced_other_field()};
  Iterable<int> it = m.entries.map((e) {
    p('fixture.dart:1615:36 ctrl_1_map_value_write_entries_map_forced_other_field.lit');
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
  p('fixture.dart:1630:6 flow_map_value_write_entries_foreach');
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
  p('fixture.dart:1646:6 ctrl_1_map_value_write_entries_foreach');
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
  p('fixture.dart:1662:6 flow_map_value_write_entries_foreach_other_field');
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
  p('fixture.dart:1678:6 ctrl_1_map_value_write_entries_foreach_other_field');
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
  p('fixture.dart:1694:6 flow_map_value_write_entries_map_lazy');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_lazy> m = {'k': Mvflow_map_value_write_entries_map_lazy()};
  m.entries.map((e) {
    p('fixture.dart:1698:17 flow_map_value_write_entries_map_lazy.lit');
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
  p('fixture.dart:1712:6 ctrl_1_map_value_write_entries_map_lazy');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_lazy> m = {'k': Mvctrl_1_map_value_write_entries_map_lazy()};
  m.entries.map((e) {
    p('fixture.dart:1716:17 ctrl_1_map_value_write_entries_map_lazy.lit');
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
  p('fixture.dart:1730:6 flow_map_value_write_entries_map_lazy_other_field');
  var s = sourceString();
  Map<String, Mvflow_map_value_write_entries_map_lazy_other_field> m = {'k': Mvflow_map_value_write_entries_map_lazy_other_field()};
  m.entries.map((e) {
    p('fixture.dart:1734:17 flow_map_value_write_entries_map_lazy_other_field.lit');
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
  p('fixture.dart:1748:6 ctrl_1_map_value_write_entries_map_lazy_other_field');
  var s = "c10";
  Map<String, Mvctrl_1_map_value_write_entries_map_lazy_other_field> m = {'k': Mvctrl_1_map_value_write_entries_map_lazy_other_field()};
  m.entries.map((e) {
    p('fixture.dart:1752:17 ctrl_1_map_value_write_entries_map_lazy_other_field.lit');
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
  p('fixture.dart:1766:6 flow_elem_write_for_in');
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
  p('fixture.dart:1782:6 ctrl_1_elem_write_for_in');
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
  p('fixture.dart:1798:6 flow_elem_write_for_in_other_field');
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
  p('fixture.dart:1814:6 ctrl_1_elem_write_for_in_other_field');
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
  p('fixture.dart:1830:6 flow_elem_write_tolist_for_in');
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
  p('fixture.dart:1846:6 ctrl_1_elem_write_tolist_for_in');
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
  p('fixture.dart:1862:6 flow_elem_write_tolist_for_in_other_field');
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
  p('fixture.dart:1878:6 ctrl_1_elem_write_tolist_for_in_other_field');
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
  p('fixture.dart:1894:6 flow_elem_write_foreach');
  var s = sourceString();
  List<Ewflow_elem_write_foreach> xs = [Ewflow_elem_write_foreach()];
  xs.forEach((e) {
    p('fixture.dart:1898:14 flow_elem_write_foreach.lit');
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
  p('fixture.dart:1911:6 ctrl_1_elem_write_foreach');
  var s = "c10";
  List<Ewctrl_1_elem_write_foreach> xs = [Ewctrl_1_elem_write_foreach()];
  xs.forEach((e) {
    p('fixture.dart:1915:14 ctrl_1_elem_write_foreach.lit');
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
  p('fixture.dart:1928:6 flow_elem_write_foreach_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_foreach_other_field> xs = [Ewflow_elem_write_foreach_other_field()];
  xs.forEach((e) {
    p('fixture.dart:1932:14 flow_elem_write_foreach_other_field.lit');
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
  p('fixture.dart:1945:6 ctrl_1_elem_write_foreach_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_foreach_other_field> xs = [Ewctrl_1_elem_write_foreach_other_field()];
  xs.forEach((e) {
    p('fixture.dart:1949:14 ctrl_1_elem_write_foreach_other_field.lit');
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
  p('fixture.dart:1962:6 flow_elem_write_map_forced');
  var s = sourceString();
  List<Ewflow_elem_write_map_forced> xs = [Ewflow_elem_write_map_forced()];
  xs.map((e) {
    p('fixture.dart:1966:10 flow_elem_write_map_forced.lit');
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
  p('fixture.dart:1980:6 ctrl_1_elem_write_map_forced');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_forced> xs = [Ewctrl_1_elem_write_map_forced()];
  xs.map((e) {
    p('fixture.dart:1984:10 ctrl_1_elem_write_map_forced.lit');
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
  p('fixture.dart:1998:6 flow_elem_write_map_forced_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_map_forced_other_field> xs = [Ewflow_elem_write_map_forced_other_field()];
  xs.map((e) {
    p('fixture.dart:2002:10 flow_elem_write_map_forced_other_field.lit');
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
  p('fixture.dart:2016:6 ctrl_1_elem_write_map_forced_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_forced_other_field> xs = [Ewctrl_1_elem_write_map_forced_other_field()];
  xs.map((e) {
    p('fixture.dart:2020:10 ctrl_1_elem_write_map_forced_other_field.lit');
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
  p('fixture.dart:2034:6 flow_elem_write_map_lazy');
  var s = sourceString();
  List<Ewflow_elem_write_map_lazy> xs = [Ewflow_elem_write_map_lazy()];
  xs.map((e) {
    p('fixture.dart:2038:10 flow_elem_write_map_lazy.lit');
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
  p('fixture.dart:2052:6 ctrl_1_elem_write_map_lazy');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_lazy> xs = [Ewctrl_1_elem_write_map_lazy()];
  xs.map((e) {
    p('fixture.dart:2056:10 ctrl_1_elem_write_map_lazy.lit');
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
  p('fixture.dart:2070:6 flow_elem_write_map_lazy_other_field');
  var s = sourceString();
  List<Ewflow_elem_write_map_lazy_other_field> xs = [Ewflow_elem_write_map_lazy_other_field()];
  xs.map((e) {
    p('fixture.dart:2074:10 flow_elem_write_map_lazy_other_field.lit');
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
  p('fixture.dart:2088:6 ctrl_1_elem_write_map_lazy_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_map_lazy_other_field> xs = [Ewctrl_1_elem_write_map_lazy_other_field()];
  xs.map((e) {
    p('fixture.dart:2092:10 ctrl_1_elem_write_map_lazy_other_field.lit');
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
  p('fixture.dart:2106:6 flow_elem_write_index');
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
  p('fixture.dart:2120:6 ctrl_1_elem_write_index');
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
  p('fixture.dart:2134:6 flow_elem_write_index_other_field');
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
  p('fixture.dart:2148:6 ctrl_1_elem_write_index_other_field');
  var s = "c10";
  List<Ewctrl_1_elem_write_index_other_field> xs = [Ewctrl_1_elem_write_index_other_field()];
  xs[0].g = s;
  var r = xs[0].f;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_add_elem': flow_list_add_elem, 'ctrl_1_list_add_elem': ctrl_1_list_add_elem, 'flow_list_add_other': flow_list_add_other, 'ctrl_1_list_add_other': ctrl_1_list_add_other, 'flow_list_addall_elem': flow_list_addall_elem, 'ctrl_1_list_addall_elem': ctrl_1_list_addall_elem, 'flow_list_insert_elem': flow_list_insert_elem, 'ctrl_1_list_insert_elem': ctrl_1_list_insert_elem, 'flow_list_removeat_elem': flow_list_removeat_elem, 'ctrl_1_list_removeat_elem': ctrl_1_list_removeat_elem, 'flow_list_removeat_other': flow_list_removeat_other, 'ctrl_1_list_removeat_other': ctrl_1_list_removeat_other, 'flow_list_removelast_elem': flow_list_removelast_elem, 'ctrl_1_list_removelast_elem': ctrl_1_list_removelast_elem, 'flow_list_sort_elem': flow_list_sort_elem, 'ctrl_1_list_sort_elem': ctrl_1_list_sort_elem, 'flow_list_sort_other': flow_list_sort_other, 'ctrl_1_list_sort_other': ctrl_1_list_sort_other, 'flow_list_sort_index': flow_list_sort_index, 'ctrl_1_list_sort_index': ctrl_1_list_sort_index, 'flow_list_sublist_elem': flow_list_sublist_elem, 'ctrl_1_list_sublist_elem': ctrl_1_list_sublist_elem, 'flow_list_reversed_elem': flow_list_reversed_elem, 'ctrl_1_list_reversed_elem': ctrl_1_list_reversed_elem, 'flow_list_reversed_other': flow_list_reversed_other, 'ctrl_1_list_reversed_other': ctrl_1_list_reversed_other, 'flow_list_indexof_key': flow_list_indexof_key, 'ctrl_1_list_indexof_key': ctrl_1_list_indexof_key, 'flow_list_contains_elem': flow_list_contains_elem, 'ctrl_1_list_contains_elem': ctrl_1_list_contains_elem, 'flow_list_from_elem': flow_list_from_elem, 'ctrl_1_list_from_elem': ctrl_1_list_from_elem, 'flow_iterable_first_elem': flow_iterable_first_elem, 'ctrl_1_iterable_first_elem': ctrl_1_iterable_first_elem, 'flow_iterable_last_other': flow_iterable_last_other, 'ctrl_1_iterable_last_other': ctrl_1_iterable_last_other, 'flow_iterable_join_elem': flow_iterable_join_elem, 'ctrl_1_iterable_join_elem': ctrl_1_iterable_join_elem, 'flow_iterable_join_len': flow_iterable_join_len, 'ctrl_1_iterable_join_len': ctrl_1_iterable_join_len, 'flow_iterable_skip_elem': flow_iterable_skip_elem, 'ctrl_1_iterable_skip_elem': ctrl_1_iterable_skip_elem, 'flow_iterable_take_other': flow_iterable_take_other, 'ctrl_1_iterable_take_other': ctrl_1_iterable_take_other, 'flow_iterable_followedby_elem': flow_iterable_followedby_elem, 'ctrl_1_iterable_followedby_elem': ctrl_1_iterable_followedby_elem, 'flow_iterable_toset_elem': flow_iterable_toset_elem, 'ctrl_1_iterable_toset_elem': ctrl_1_iterable_toset_elem, 'flow_set_add_elem': flow_set_add_elem, 'ctrl_1_set_add_elem': ctrl_1_set_add_elem, 'flow_set_contains_elem': flow_set_contains_elem, 'ctrl_1_set_contains_elem': ctrl_1_set_contains_elem, 'flow_set_union_elem': flow_set_union_elem, 'ctrl_1_set_union_elem': ctrl_1_set_union_elem, 'flow_list_removewhere_pass': flow_list_removewhere_pass, 'ctrl_1_list_removewhere_pass': ctrl_1_list_removewhere_pass, 'flow_list_removewhere_const': flow_list_removewhere_const, 'ctrl_1_list_removewhere_const': ctrl_1_list_removewhere_const, 'flow_list_sort_pass': flow_list_sort_pass, 'ctrl_1_list_sort_pass': ctrl_1_list_sort_pass, 'flow_list_foreach_mod': flow_list_foreach_mod, 'ctrl_1_list_foreach_mod': ctrl_1_list_foreach_mod, 'flow_list_foreach_const': flow_list_foreach_const, 'ctrl_1_list_foreach_const': ctrl_1_list_foreach_const, 'flow_iterable_map_mod': flow_iterable_map_mod, 'ctrl_1_iterable_map_mod': ctrl_1_iterable_map_mod, 'flow_iterable_map_const': flow_iterable_map_const, 'ctrl_1_iterable_map_const': ctrl_1_iterable_map_const, 'flow_iterable_where_pass': flow_iterable_where_pass, 'ctrl_1_iterable_where_pass': ctrl_1_iterable_where_pass, 'flow_iterable_where_const': flow_iterable_where_const, 'ctrl_1_iterable_where_const': ctrl_1_iterable_where_const, 'flow_iterable_where_startswith': flow_iterable_where_startswith, 'ctrl_1_iterable_where_startswith': ctrl_1_iterable_where_startswith, 'flow_iterable_expand_mod': flow_iterable_expand_mod, 'ctrl_1_iterable_expand_mod': ctrl_1_iterable_expand_mod, 'flow_iterable_expand_const': flow_iterable_expand_const, 'ctrl_1_iterable_expand_const': ctrl_1_iterable_expand_const, 'flow_iterable_fold_mod': flow_iterable_fold_mod, 'ctrl_1_iterable_fold_mod': ctrl_1_iterable_fold_mod, 'flow_iterable_fold_pass': flow_iterable_fold_pass, 'ctrl_1_iterable_fold_pass': ctrl_1_iterable_fold_pass, 'flow_iterable_fold_const': flow_iterable_fold_const, 'ctrl_1_iterable_fold_const': ctrl_1_iterable_fold_const, 'flow_iterable_reduce_mod': flow_iterable_reduce_mod, 'ctrl_1_iterable_reduce_mod': ctrl_1_iterable_reduce_mod, 'flow_iterable_reduce_const': flow_iterable_reduce_const, 'ctrl_1_iterable_reduce_const': ctrl_1_iterable_reduce_const, 'flow_iterable_reduce_other': flow_iterable_reduce_other, 'ctrl_1_iterable_reduce_other': ctrl_1_iterable_reduce_other, 'flow_iterable_firstwhere_pass': flow_iterable_firstwhere_pass, 'ctrl_1_iterable_firstwhere_pass': ctrl_1_iterable_firstwhere_pass, 'flow_iterable_firstwhere_const': flow_iterable_firstwhere_const, 'ctrl_1_iterable_firstwhere_const': ctrl_1_iterable_firstwhere_const, 'flow_iterable_any_pass': flow_iterable_any_pass, 'ctrl_1_iterable_any_pass': ctrl_1_iterable_any_pass, 'flow_iterable_any_const': flow_iterable_any_const, 'ctrl_1_iterable_any_const': ctrl_1_iterable_any_const, 'flow_map_addall_val': flow_map_addall_val, 'ctrl_1_map_addall_val': ctrl_1_map_addall_val, 'flow_map_from_val': flow_map_from_val, 'ctrl_1_map_from_val': ctrl_1_map_from_val, 'flow_map_entries_val': flow_map_entries_val, 'ctrl_1_map_entries_val': ctrl_1_map_entries_val, 'flow_map_entries_key': flow_map_entries_key, 'ctrl_1_map_entries_key': ctrl_1_map_entries_key, 'flow_map_keys_key': flow_map_keys_key, 'ctrl_1_map_keys_key': ctrl_1_map_keys_key, 'flow_map_keys_val': flow_map_keys_val, 'ctrl_1_map_keys_val': ctrl_1_map_keys_val, 'flow_map_values_val': flow_map_values_val, 'ctrl_1_map_values_val': ctrl_1_map_values_val, 'flow_map_values_key': flow_map_values_key, 'ctrl_1_map_values_key': ctrl_1_map_values_key, 'flow_map_remove_val': flow_map_remove_val, 'ctrl_1_map_remove_val': ctrl_1_map_remove_val, 'flow_map_containskey_key': flow_map_containskey_key, 'ctrl_1_map_containskey_key': ctrl_1_map_containskey_key, 'flow_map_putifabsent_mod': flow_map_putifabsent_mod, 'ctrl_1_map_putifabsent_mod': ctrl_1_map_putifabsent_mod, 'flow_map_putifabsent_const': flow_map_putifabsent_const, 'ctrl_1_map_putifabsent_const': ctrl_1_map_putifabsent_const, 'flow_map_update_mod': flow_map_update_mod, 'ctrl_1_map_update_mod': ctrl_1_map_update_mod, 'flow_map_update_const': flow_map_update_const, 'ctrl_1_map_update_const': ctrl_1_map_update_const, 'flow_map_foreach_mod': flow_map_foreach_mod, 'ctrl_1_map_foreach_mod': ctrl_1_map_foreach_mod, 'flow_map_foreach_const': flow_map_foreach_const, 'ctrl_1_map_foreach_const': ctrl_1_map_foreach_const, 'flow_map_removewhere_pass': flow_map_removewhere_pass, 'ctrl_1_map_removewhere_pass': ctrl_1_map_removewhere_pass, 'flow_map_map_mod': flow_map_map_mod, 'ctrl_1_map_map_mod': ctrl_1_map_map_mod, 'flow_map_value_write_values_loop': flow_map_value_write_values_loop, 'ctrl_1_map_value_write_values_loop': ctrl_1_map_value_write_values_loop, 'flow_map_value_write_values_loop_other_field': flow_map_value_write_values_loop_other_field, 'ctrl_1_map_value_write_values_loop_other_field': ctrl_1_map_value_write_values_loop_other_field, 'flow_map_value_write_values_tolist_loop': flow_map_value_write_values_tolist_loop, 'ctrl_1_map_value_write_values_tolist_loop': ctrl_1_map_value_write_values_tolist_loop, 'flow_map_value_write_values_tolist_loop_other_field': flow_map_value_write_values_tolist_loop_other_field, 'ctrl_1_map_value_write_values_tolist_loop_other_field': ctrl_1_map_value_write_values_tolist_loop_other_field, 'flow_map_value_write_values_var_loop': flow_map_value_write_values_var_loop, 'ctrl_1_map_value_write_values_var_loop': ctrl_1_map_value_write_values_var_loop, 'flow_map_value_write_values_var_loop_other_field': flow_map_value_write_values_var_loop_other_field, 'ctrl_1_map_value_write_values_var_loop_other_field': ctrl_1_map_value_write_values_var_loop_other_field, 'flow_map_value_write_entries_map_forced': flow_map_value_write_entries_map_forced, 'ctrl_1_map_value_write_entries_map_forced': ctrl_1_map_value_write_entries_map_forced, 'flow_map_value_write_entries_map_forced_other_field': flow_map_value_write_entries_map_forced_other_field, 'ctrl_1_map_value_write_entries_map_forced_other_field': ctrl_1_map_value_write_entries_map_forced_other_field, 'flow_map_value_write_entries_foreach': flow_map_value_write_entries_foreach, 'ctrl_1_map_value_write_entries_foreach': ctrl_1_map_value_write_entries_foreach, 'flow_map_value_write_entries_foreach_other_field': flow_map_value_write_entries_foreach_other_field, 'ctrl_1_map_value_write_entries_foreach_other_field': ctrl_1_map_value_write_entries_foreach_other_field, 'flow_map_value_write_entries_map_lazy': flow_map_value_write_entries_map_lazy, 'ctrl_1_map_value_write_entries_map_lazy': ctrl_1_map_value_write_entries_map_lazy, 'flow_map_value_write_entries_map_lazy_other_field': flow_map_value_write_entries_map_lazy_other_field, 'ctrl_1_map_value_write_entries_map_lazy_other_field': ctrl_1_map_value_write_entries_map_lazy_other_field, 'flow_elem_write_for_in': flow_elem_write_for_in, 'ctrl_1_elem_write_for_in': ctrl_1_elem_write_for_in, 'flow_elem_write_for_in_other_field': flow_elem_write_for_in_other_field, 'ctrl_1_elem_write_for_in_other_field': ctrl_1_elem_write_for_in_other_field, 'flow_elem_write_tolist_for_in': flow_elem_write_tolist_for_in, 'ctrl_1_elem_write_tolist_for_in': ctrl_1_elem_write_tolist_for_in, 'flow_elem_write_tolist_for_in_other_field': flow_elem_write_tolist_for_in_other_field, 'ctrl_1_elem_write_tolist_for_in_other_field': ctrl_1_elem_write_tolist_for_in_other_field, 'flow_elem_write_foreach': flow_elem_write_foreach, 'ctrl_1_elem_write_foreach': ctrl_1_elem_write_foreach, 'flow_elem_write_foreach_other_field': flow_elem_write_foreach_other_field, 'ctrl_1_elem_write_foreach_other_field': ctrl_1_elem_write_foreach_other_field, 'flow_elem_write_map_forced': flow_elem_write_map_forced, 'ctrl_1_elem_write_map_forced': ctrl_1_elem_write_map_forced, 'flow_elem_write_map_forced_other_field': flow_elem_write_map_forced_other_field, 'ctrl_1_elem_write_map_forced_other_field': ctrl_1_elem_write_map_forced_other_field, 'flow_elem_write_map_lazy': flow_elem_write_map_lazy, 'ctrl_1_elem_write_map_lazy': ctrl_1_elem_write_map_lazy, 'flow_elem_write_map_lazy_other_field': flow_elem_write_map_lazy_other_field, 'ctrl_1_elem_write_map_lazy_other_field': ctrl_1_elem_write_map_lazy_other_field, 'flow_elem_write_index': flow_elem_write_index, 'ctrl_1_elem_write_index': ctrl_1_elem_write_index, 'flow_elem_write_index_other_field': flow_elem_write_index_other_field, 'ctrl_1_elem_write_index_other_field': ctrl_1_elem_write_index_other_field};
