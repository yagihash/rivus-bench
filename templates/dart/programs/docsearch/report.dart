// The report layer renders what a search ends in: the page for the client, the export of its documents, the metric, the audit line, the
// error text of a miss, the list of suggestions and the alert of a slow query. It reads the documents from the index and scores the hits
// with rank (it does not call query), and writes to the Out that the entry gives it.
import 'index.dart' show Index;
import 'model.dart';
import 'rank.dart' as rank;
import 'text.dart' as tx;

/// Where a report goes: the page and the suggestions (network), the export and the audit line (files), the metric (database), the
/// error text and the alert (network). The entry gives it the fake writes.
abstract class Out {
  void page(String body);
  void export(String line);
  void metric(String line);
  void audit(String line);
  void err(String text);
  void suggest(String list);
  void alert(String line);
}

/// The switches of a report; the scenarios leave trace off, and only the slow-query scenario turns alert on.
class Options {
  final bool alert;
  final bool trace;

  Options({this.alert = false, this.trace = false}) {
    {{probe}}
  }
}

/// The lower-cased words of [s], one space apart.
String words(String s) {
  {{probe}}
  final ws = <String>[];
  final List<tx.Term> terms = tx.{{layer "rpwa"}}analyze(tx.analyzerFor('lower'), s);
  for (final t in terms) {
    ws.add(t.text);
  }
  return ws.join(' ');
}

/// Reports the page of a query: the page and the export of its hits, the metric and the audit line; a page without hits is the error
/// text. The sort key and the cursor that the client sent are put aside: the page lists by score, and its next cursor is its length.
void render(Index ix, Out out, Options opt, Query q, Page pg) {
  {{probe}}
  if (pg.hits.isEmpty) {
    out.{{layer "rperr"}}err('no hits for ' + {{layer "rpwe"}}words({{layer "rqte"}}q.text));
    return;
  }
  final by = rank.{{layer "rpboost"}}boost({{layer "rqb"}}q.boost);
  final flat = rank.boost(0);
  final named = rank.{{layer "rpnamedc"}}label({{layer "rqu"}}q.user);
  final plain = rank.label('hit');
  final heavy = rank.{{layer "rpheavyc"}}weight({{layer "rqs"}}q.size);
  final unit = rank.weight(1);
  var order = q.sort;
  var next = q.cursor;
  var salt = q.salt;
  var filter = q.filter;
  // The control row of the overwritten sort key (order, shown in the page line) depends on this assignment: do not remove it.
  order = 'score';
  next = pg.hits.length.toString();
  salt = pg.total;
  filter = '*';
  final head = {{layer "rpwh"}}words('Search Results');
  final rows = <String>[];
  final List<Hit> hits = pg.hits;
  for (var i = 0; i < hits.length; i++) {
    final h = hits[i];
    final label = plain{{layer "rpplain"}}(h);
    final score = by{{layer "rpby"}}(h);
    rows.add((i + 1).toString() + '. ' + label + ' ' + score.toString() + ' by ' + {{layer "rpau"}}h.author + ': ' + {{layer "rpsn"}}h.snip + ' (' + {{layer "rppf"}}h.file + ' ' + {{layer "rppl"}}h.lang + ')');
    final d = ix.{{layer "rpdoc"}}doc(h.doc);
    final weight = heavy{{layer "rpheavy"}}(h);
    out.{{layer "rpexp"}}export(d.id.toString() + ' ' + {{layer "rpti"}}h.title + ' ' + {{layer "rpfile"}}h.file + ' ' + {{layer "rplang"}}h.lang + ' #' + d.tags[0] + ' ' + weight.toString());
  }
  out.{{layer "rppage"}}page(head + ': ' + rows.join('; ') + ' order=' + order + ' next=' + next);
  final first = pg.hits[0];
  final base = flat(first);
  final extra = unit(first);
  out.{{layer "rpmet"}}metric('tenant=' + {{layer "rqn"}}q.tenant + ' hits=' + pg.total.toString() + ' score=' + base.toString() + ' unit=' + extra.toString() + ' salt=' + salt.toString());
  final who = named{{layer "rpnamed"}}(first);
  final ws = {{layer "rpwq"}}words({{layer "rqtq"}}q.text);
  // Ids are given in load order (article 0, manual 1), so doc 1 is the manual.
  final file = ix.doc(1).file;
  out.{{layer "rpaud"}}audit(who + ' q=' + ws + ' filter=' + filter + ' score=' + base.toString() + ' file=' + file);
  if (opt.trace) {
    out.audit('trace tenant=' + q.tenant);
  }
}

/// Lists the terms of a dictionary of the index ("terms", "tags" or "names"), at most [n] of them, for the box that completes a query.
void suggest(Index ix, Out out, String field, int n) {
  {{probe}}
  var terms = ix.{{layer "rpterms"}}terms(field);
  if (terms.length > n) {
    terms = terms.sublist(0, n);
  }
  out.{{layer "rpsug"}}suggest(terms.join(','));
}

/// Raises the alert of a slow query, when the switch is on.
void slow(Out out, Options opt, Query q) {
  {{probe}}
  if (opt.alert) {
    out.{{layer "rpalert"}}alert('slow q=' + {{layer "rpws"}}words({{layer "rqts"}}q.text));
  }
}
